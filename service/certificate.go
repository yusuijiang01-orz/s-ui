package service

import (
	"bufio"
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/config"
)

const certificateRenewBeforeDays = 7

var certificateIssueMu sync.Mutex

type CertificateStatus struct {
	Configured       bool      `json:"configured"`
	Managed          bool      `json:"managed"`
	RenewalSupported bool      `json:"renewalSupported"`
	AutoRenewEnabled bool      `json:"autoRenewEnabled"`
	ManualDNS        bool      `json:"manualDNS"`
	Domain           string    `json:"domain"`
	ExpiresAt        time.Time `json:"expiresAt"`
	RemainingDays    int       `json:"remainingDays"`
	RenewBeforeDays  int       `json:"renewBeforeDays"`
	NextRenewalAt    time.Time `json:"nextRenewalAt"`
	Error            string    `json:"error,omitempty"`
}

type CertificateIssueResult struct {
	Status          CertificateStatus `json:"status"`
	WebCertFile     string            `json:"webCertFile"`
	WebKeyFile      string            `json:"webKeyFile"`
	RestartRequired bool              `json:"restartRequired"`
}

type acmeCertificate struct {
	domain    string
	ecc       bool
	confPath  string
	removed   bool
	manualDNS bool
	values    map[string]string
}

func GetCertificateStatus() CertificateStatus {
	status, _, _ := readCertificateStatus()
	return status
}

// EnsureCertificateAutoRenewal configures acme.sh's own scheduled renewer.
// The renewal threshold is stored in the per-certificate config so a restart
// of S-UI does not change it.
func EnsureCertificateAutoRenewal() error {
	status, cert, err := readCertificateStatus()
	if err != nil || !status.Managed || cert.removed || cert.manualDNS {
		return err
	}
	if err := configureRenewalWindow(status.ExpiresAt, cert.confPath); err != nil {
		return err
	}
	if !hasACMECron() {
		if err := runACMEInHome(acmeHomeFromPath(cert.confPath), "--install-cronjob"); err != nil {
			return err
		}
	}
	return renewIfDue(cert)
}

func SetCertificateAutoRenewal(enabled bool) (CertificateStatus, error) {
	status, cert, err := readCertificateStatus()
	if err != nil {
		return status, err
	}
	if !status.Configured {
		return status, fmt.Errorf("no valid panel certificate is configured")
	}
	if cert != nil && cert.manualDNS {
		return status, fmt.Errorf("this certificate uses manual DNS validation and cannot renew unattended")
	}
	if !status.RenewalSupported || cert == nil {
		return status, fmt.Errorf("automatic renewal is available only for certificates managed by acme.sh")
	}

	if enabled {
		if cert.removed {
			activePath := strings.TrimSuffix(cert.confPath, ".removed")
			if _, statErr := os.Stat(activePath); statErr == nil {
				return status, fmt.Errorf("acme.sh already has an active renewal config for this certificate")
			}
			if err := os.Rename(cert.confPath, activePath); err != nil {
				return status, fmt.Errorf("restore acme.sh renewal config: %w", err)
			}
			cert.confPath = activePath
			cert.removed = false
		}
		if err := configureRenewalWindow(status.ExpiresAt, cert.confPath); err != nil {
			return status, err
		}
		if !hasACMECron() {
			if err := runACMEInHome(acmeHomeFromPath(cert.confPath), "--install-cronjob"); err != nil {
				return status, err
			}
		}
		if err := renewIfDue(cert); err != nil {
			return status, err
		}
	} else if !cert.removed {
		args := []string{"--remove", "-d", cert.domain}
		if cert.ecc {
			args = append(args, "--ecc")
		}
		if err := runACMEInHome(acmeHomeFromPath(cert.confPath), args...); err != nil {
			return status, err
		}
	}
	return GetCertificateStatus(), nil
}

// IssuePanelCertificate issues or force-renews the panel domain certificate,
// installs it into the paths configured by S-UI, and enables automatic renewal.
func IssuePanelCertificate() (CertificateIssueResult, error) {
	certificateIssueMu.Lock()
	defer certificateIssueMu.Unlock()

	result := CertificateIssueResult{}
	if runtime.GOOS != "linux" {
		return result, fmt.Errorf("certificate issuance is available on Linux only")
	}
	settingService := &SettingService{}
	settings, err := settingService.GetAllSetting()
	if err != nil {
		return result, err
	}
	domain := strings.TrimSuffix(strings.TrimSpace((*settings)["webDomain"]), ".")
	if !validCertificateDomain(domain) {
		return result, fmt.Errorf("set a valid public domain in the panel domain setting first")
	}

	certFile := strings.TrimSpace((*settings)["webCertFile"])
	keyFile := strings.TrimSpace((*settings)["webKeyFile"])
	if (certFile == "") != (keyFile == "") {
		return result, fmt.Errorf("configure both the panel certificate and private-key paths, or clear both")
	}
	pathsNeedSaving := certFile == "" && keyFile == ""
	if pathsNeedSaving {
		certDir := filepath.Join(serviceDataDir(), "cert", domain)
		if err = os.MkdirAll(certDir, 0700); err != nil {
			return result, fmt.Errorf("create certificate directory: %w", err)
		}
		certFile = filepath.Join(certDir, "fullchain.pem")
		keyFile = filepath.Join(certDir, "privkey.pem")
	}
	if filepath.Clean(certFile) == filepath.Clean(keyFile) {
		return result, fmt.Errorf("certificate and private-key paths must be different")
	}
	if err = os.MkdirAll(filepath.Dir(certFile), 0755); err != nil {
		return result, fmt.Errorf("create certificate output directory: %w", err)
	}
	if err = os.MkdirAll(filepath.Dir(keyFile), 0700); err != nil {
		return result, fmt.Errorf("create private-key output directory: %w", err)
	}

	acmeHome := acmeHomeFromPath(certFile, keyFile)
	if acmeHome == "" {
		acmeHome = defaultACMEHome()
	}
	if _, err = os.Stat(filepath.Join(acmeHome, "acme.sh")); err != nil {
		if _, lookErr := exec.LookPath("acme.sh"); lookErr != nil {
			if err = installACME(acmeHome); err != nil {
				return result, err
			}
		}
	}

	existing, findErr := findACMECertificateByDomain(domain, acmeHome)
	if findErr != nil {
		return result, findErr
	}
	var issuedECC bool
	if existing != nil && !existing.removed && !existing.manualDNS {
		args := []string{"--renew", "-d", domain, "--force"}
		if existing.ecc {
			args = append(args, "--ecc")
		}
		if err = runACMEInHome(acmeHome, args...); err != nil {
			return result, fmt.Errorf("certificate renewal failed; check DNS, network access, and the acme.sh log")
		}
		issuedECC = existing.ecc
	} else {
		// For a new certificate, a removed entry, or a previous manual-DNS
		// entry without reusable credentials, issue via HTTP-01 on port 80.
		args := []string{"--issue", "--server", "letsencrypt", "-d", domain, "--standalone", "--httpport", "80", "-k", "ec-256", "--force"}
		if err = runACMEInHome(acmeHome, args...); err != nil {
			return result, fmt.Errorf("certificate request failed; make sure this domain resolves to the server and public TCP port 80 is reachable")
		}
		issuedECC = true
	}

	managed, err := findACMECertificateByDomain(domain, acmeHome)
	if err != nil {
		return result, err
	}
	if managed == nil {
		return result, fmt.Errorf("acme.sh issued the certificate but its renewal configuration could not be found")
	}
	if managed.ecc != issuedECC {
		issuedECC = managed.ecc
	}
	if !certificatePathsMatch(certFile, keyFile, managed, acmeHome) {
		args := []string{"--install-cert", "-d", domain, "--key-file", keyFile, "--fullchain-file", certFile}
		if issuedECC {
			args = append(args, "--ecc")
		}
		if err = runACMEInHome(acmeHome, args...); err != nil {
			return result, fmt.Errorf("certificate was issued but could not be installed into the panel paths; check file permissions")
		}
	}

	leaf, err := readX509Certificate(certFile)
	if err != nil {
		return result, fmt.Errorf("certificate was issued but the installed certificate could not be read")
	}
	if pathsNeedSaving {
		if err = settingService.saveSetting("webCertFile", certFile); err != nil {
			return result, fmt.Errorf("certificate installed, but saving the panel certificate path failed: %w", err)
		}
		if err = settingService.saveSetting("webKeyFile", keyFile); err != nil {
			return result, fmt.Errorf("certificate installed, but saving the panel key path failed: %w", err)
		}
	}

	managed, err = findACMECertificateByDomain(domain, acmeHome)
	if err != nil || managed == nil {
		if err == nil {
			err = fmt.Errorf("acme.sh renewal configuration could not be found after installation")
		}
		return result, err
	}
	if managed.removed {
		activePath := strings.TrimSuffix(managed.confPath, ".removed")
		if _, statErr := os.Stat(activePath); statErr == nil {
			return result, fmt.Errorf("another active acme.sh renewal entry already exists for this domain")
		}
		if err = os.Rename(managed.confPath, activePath); err != nil {
			return result, fmt.Errorf("certificate installed, but enabling automatic renewal failed: %w", err)
		}
		managed.confPath = activePath
		managed.removed = false
	}
	if err = configureRenewalWindow(leaf.NotAfter, managed.confPath); err != nil {
		return result, fmt.Errorf("certificate installed, but setting its automatic renewal schedule failed: %w", err)
	}
	if !hasACMECron() {
		if err = runACMEInHome(acmeHome, "--install-cronjob"); err != nil {
			return result, fmt.Errorf("certificate installed, but acme.sh could not enable its scheduled renewer")
		}
	}

	result.Status = GetCertificateStatus()
	result.WebCertFile = certFile
	result.WebKeyFile = keyFile
	result.RestartRequired = pathsNeedSaving
	if pathsNeedSaving {
		if err = (&PanelService{}).RestartPanel(5 * time.Second); err != nil {
			return result, fmt.Errorf("certificate installed, but the panel could not be restarted to apply it: %w", err)
		}
	}
	return result, nil
}

func findACMECertificateByDomain(domain, acmeHome string) (*acmeCertificate, error) {
	if acmeHome == "" {
		acmeHome = defaultACMEHome()
	}
	for _, dirName := range []string{domain + "_ecc", domain} {
		base := filepath.Join(acmeHome, dirName, domain+".conf")
		confPath := base
		removed := false
		if _, err := os.Stat(confPath); err != nil {
			confPath = base + ".removed"
			if _, removedErr := os.Stat(confPath); removedErr != nil {
				continue
			}
			removed = true
		}
		values, err := readACMEConfig(confPath)
		if err != nil {
			return nil, err
		}
		return &acmeCertificate{
			domain:    firstNonEmpty(values["Le_Domain"], domain),
			ecc:       strings.HasSuffix(dirName, "_ecc"),
			confPath:  confPath,
			removed:   removed,
			manualDNS: strings.EqualFold(values["Le_Webroot"], "dns") && values["Le_DNS"] == "",
			values:    values,
		}, nil
	}
	return nil, nil
}

func validCertificateDomain(domain string) bool {
	if len(domain) < 4 || len(domain) > 253 || net.ParseIP(domain) != nil || strings.Contains(domain, "*") {
		return false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

func readCertificateStatus() (CertificateStatus, *acmeCertificate, error) {
	status := CertificateStatus{RenewBeforeDays: certificateRenewBeforeDays}
	settings, err := (&SettingService{}).GetAllSetting()
	if err != nil {
		status.Error = err.Error()
		return status, nil, err
	}
	certFile := strings.TrimSpace((*settings)["webCertFile"])
	keyFile := strings.TrimSpace((*settings)["webKeyFile"])
	if certFile == "" || keyFile == "" {
		return status, nil, nil
	}
	status.Configured = true

	cert, err := readX509Certificate(certFile)
	if err != nil {
		status.Error = "cannot read configured panel certificate: " + err.Error()
		return status, nil, nil
	}
	status.Domain = strings.TrimSpace((*settings)["webDomain"])
	if status.Domain == "" {
		status.Domain = cert.Subject.CommonName
	}
	status.ExpiresAt = cert.NotAfter
	remaining := time.Until(cert.NotAfter)
	status.RemainingDays = int(remaining / (24 * time.Hour))
	if remaining > 0 && remaining%(24*time.Hour) != 0 {
		status.RemainingDays++
	} else if remaining < 0 && remaining%(24*time.Hour) != 0 {
		status.RemainingDays--
	}

	managed, err := findACMECertificate(certFile, keyFile, status.Domain, cert)
	if err != nil {
		status.Error = err.Error()
		return status, nil, nil
	}
	if managed == nil {
		return status, nil, nil
	}
	status.Managed = true
	status.ManualDNS = managed.manualDNS
	status.RenewalSupported = !managed.manualDNS
	status.AutoRenewEnabled = !managed.removed && !managed.manualDNS && hasACMECron()
	if next := managed.values["Le_NextRenewTime"]; next != "" {
		if unix, parseErr := strconv.ParseInt(next, 10, 64); parseErr == nil {
			status.NextRenewalAt = time.Unix(unix, 0)
		}
	}
	return status, managed, nil
}

func readX509Certificate(path string) (*x509.Certificate, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(data)
	if block != nil {
		return x509.ParseCertificate(block.Bytes)
	}
	return x509.ParseCertificate(data)
}

func findACMECertificate(certFile, keyFile, panelDomain string, leaf *x509.Certificate) (*acmeCertificate, error) {
	acmeHome := acmeHomeFromPath(certFile, keyFile)
	if acmeHome == "" {
		acmeHome = defaultACMEHome()
	}
	entries, err := os.ReadDir(acmeHome)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var pathMatch, domainMatch *acmeCertificate
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		ecc := strings.HasSuffix(dirName, "_ecc")
		domain := strings.TrimSuffix(dirName, "_ecc")
		if domain == "" || strings.Contains(domain, "_") {
			continue
		}
		base := filepath.Join(acmeHome, dirName, domain+".conf")
		removedPath := base + ".removed"
		confPath := base
		removed := false
		if _, statErr := os.Stat(confPath); statErr != nil {
			if _, removedErr := os.Stat(removedPath); removedErr != nil {
				continue
			}
			confPath, removed = removedPath, true
		}
		values, readErr := readACMEConfig(confPath)
		if readErr != nil {
			continue
		}
		cert := &acmeCertificate{
			domain:   firstNonEmpty(values["Le_Domain"], domain),
			ecc:      ecc,
			confPath: confPath,
			removed:  removed,
			values:   values,
		}
		cert.manualDNS = strings.EqualFold(values["Le_Webroot"], "dns") && values["Le_DNS"] == ""

		if certificatePathsMatch(certFile, keyFile, cert, acmeHome) {
			pathMatch = cert
			break
		}
		if domainMatchesCertificate(panelDomain, cert.domain, leaf) {
			domainMatch = cert
		}
	}
	if pathMatch != nil {
		return pathMatch, nil
	}
	return domainMatch, nil
}

func certificatePathsMatch(certFile, keyFile string, cert *acmeCertificate, acmeHome string) bool {
	domainDir := filepath.Dir(cert.confPath)
	if cert.removed {
		domainDir = strings.TrimSuffix(domainDir, ".removed")
	}
	if pathEqual(certFile, cert.values["Le_RealFullChainPath"]) && pathEqual(keyFile, cert.values["Le_RealKeyPath"]) {
		return true
	}
	if pathEqual(certFile, cert.values["Le_RealCertPath"]) && pathEqual(keyFile, cert.values["Le_RealKeyPath"]) {
		return true
	}
	certInAcme := pathWithin(certFile, acmeHome)
	keyInAcme := pathWithin(keyFile, acmeHome)
	return certInAcme && keyInAcme &&
		filepath.Dir(filepath.Clean(certFile)) == filepath.Clean(domainDir) &&
		filepath.Dir(filepath.Clean(keyFile)) == filepath.Clean(domainDir)
}

func domainMatchesCertificate(panelDomain, acmeDomain string, cert *x509.Certificate) bool {
	if strings.EqualFold(strings.TrimSuffix(panelDomain, "."), strings.TrimSuffix(acmeDomain, ".")) {
		return true
	}
	for _, name := range cert.DNSNames {
		name = strings.TrimSuffix(strings.ToLower(name), ".")
		if strings.EqualFold(panelDomain, name) || strings.HasPrefix(name, "*.") && strings.HasSuffix(strings.ToLower(panelDomain), name[1:]) {
			if strings.EqualFold(acmeDomain, name) || strings.EqualFold(acmeDomain, strings.TrimPrefix(name, "*.")) {
				return true
			}
		}
	}
	return false
}

func readACMEConfig(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), "\"'")
	}
	return values, scanner.Err()
}

func configureRenewalWindow(expiresAt time.Time, confPath string) error {
	if confPath == "" || strings.HasSuffix(confPath, ".removed") {
		return fmt.Errorf("certificate is not enabled for acme.sh renewal")
	}
	mode := os.FileMode(0600)
	if info, err := os.Stat(confPath); err != nil {
		return err
	} else if info.Mode().Perm() != 0 {
		mode = info.Mode().Perm()
	}
	data, err := os.ReadFile(confPath)
	if err != nil {
		return err
	}
	values := map[string]string{
		// acme.sh caps Le_RenewalDays at 80. Keep a valid value so it
		// schedules future renewals at the earliest supported point; the
		// explicit next-renew timestamp below targets seven days before expiry.
		"Le_RenewalDays":      "80",
		"Le_NextRenewTime":    fmt.Sprint(expiresAt.Add(-certificateRenewBeforeDays * 24 * time.Hour).Unix()),
		"Le_NextRenewTimeStr": expiresAt.Add(-certificateRenewBeforeDays * 24 * time.Hour).UTC().Format("2006-01-02 15:04:05 MST"),
	}
	lines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	seen := make(map[string]bool, len(values))
	updated := make([]string, 0, len(lines)+len(values))
	for _, line := range lines {
		key, _, ok := strings.Cut(strings.TrimSpace(line), "=")
		if replacement, replace := values[key]; ok && replace {
			if !seen[key] {
				updated = append(updated, key+"=\""+replacement+"\"")
				seen[key] = true
			}
			continue
		}
		updated = append(updated, line)
	}
	for key, value := range values {
		if !seen[key] {
			updated = append(updated, key+"=\""+value+"\"")
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(confPath), ".s-ui-renewal-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.WriteString(strings.Join(updated, "\n") + "\n")
	}
	if err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmpPath, confPath)
}

func hasACMECron() bool {
	if runtime.GOOS != "linux" {
		return false
	}
	crontab, err := exec.LookPath("crontab")
	if err != nil {
		return false
	}
	output, err := exec.Command(crontab, "-l").Output()
	if err != nil {
		return false
	}
	text := string(output)
	return strings.Contains(text, "acme.sh") && strings.Contains(text, "--cron")
}

func runACMEInHome(acmeHome string, args ...string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("automatic certificate renewal is supported on Linux only")
	}
	if acmeHome == "" {
		acmeHome = defaultACMEHome()
	}
	homeForCommand, err := acmeHomeOwner(acmeHome)
	if err != nil {
		return err
	}
	binary := filepath.Join(acmeHome, "acme.sh")
	if _, err := os.Stat(binary); err != nil {
		binary, err = exec.LookPath("acme.sh")
		if err != nil {
			return fmt.Errorf("acme.sh is not installed")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = environmentWithHome(homeForCommand)
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("acme.sh command timed out; check its log for details")
		}
		return fmt.Errorf("acme.sh command failed; check its log for details")
	}
	return nil
}

func renewIfDue(cert *acmeCertificate) error {
	args := []string{"--renew", "-d", cert.domain}
	if cert.ecc {
		args = append(args, "--ecc")
	}
	if runtime.GOOS != "linux" {
		return fmt.Errorf("automatic certificate renewal is supported on Linux only")
	}
	binary, err := acmeBinary(acmeHomeFromPath(cert.confPath))
	if err != nil {
		return err
	}
	homeForCommand, err := acmeHomeOwner(acmeHomeFromPath(cert.confPath))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Env = environmentWithHome(homeForCommand)
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("acme.sh renewal timed out; check its log for details")
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 2 {
			return nil // acme.sh: renewal is not due yet
		}
		return fmt.Errorf("acme.sh renewal failed; check its log for details")
	}
	return nil
}

func acmeBinary(acmeHome string) (string, error) {
	if acmeHome == "" {
		acmeHome = defaultACMEHome()
	}
	if acmeHome != "" {
		binary := filepath.Join(acmeHome, "acme.sh")
		if _, err := os.Stat(binary); err == nil {
			return binary, nil
		}
	}
	if binary, err := exec.LookPath("acme.sh"); err == nil {
		return binary, nil
	}
	return "", fmt.Errorf("acme.sh is not installed")
}

func serviceDataDir() string {
	dir, err := filepath.Abs(filepath.Dir(config.GetDBFolderPath()))
	if err != nil {
		return filepath.Dir(config.GetDBFolderPath())
	}
	return dir
}

func defaultACMEHome() string {
	serviceHome := filepath.Join(serviceDataDir(), ".acme.sh")
	if _, err := os.Stat(filepath.Join(serviceHome, "acme.sh")); err == nil {
		return serviceHome
	}
	if userHome, err := currentHomeDir(); err == nil {
		userACMEHome := filepath.Join(userHome, ".acme.sh")
		if _, statErr := os.Stat(filepath.Join(userACMEHome, "acme.sh")); statErr == nil {
			return userACMEHome
		}
	}
	return serviceHome
}

func installACME(acmeHome string) error {
	if err := os.MkdirAll(acmeHome, 0700); err != nil {
		return fmt.Errorf("create acme.sh directory: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	// Download the official installer entrypoint directly. get.acme.sh is a
	// wrapper that can print "Install error" but still exit successfully, which
	// hides failures downloading or installing the actual acme.sh executable.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://raw.githubusercontent.com/acmesh-official/acme.sh/master/acme.sh", nil)
	if err != nil {
		return fmt.Errorf("prepare acme.sh installer: %w", err)
	}
	resp, err := (&http.Client{Timeout: 4 * time.Minute}).Do(req)
	if err != nil {
		return fmt.Errorf("download acme.sh installer: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("download acme.sh installer: HTTP %s", resp.Status)
	}
	installer, err := os.CreateTemp("", "s-ui-acme-installer-*.sh")
	if err != nil {
		return fmt.Errorf("create temporary acme.sh installer: %w", err)
	}
	installerPath := installer.Name()
	defer os.Remove(installerPath)
	if _, err = io.Copy(installer, io.LimitReader(resp.Body, 8<<20)); err != nil {
		installer.Close()
		return fmt.Errorf("save acme.sh installer: %w", err)
	}
	if err = installer.Close(); err != nil {
		return fmt.Errorf("save acme.sh installer: %w", err)
	}
	cmd := exec.CommandContext(ctx, "sh", installerPath, "--install-online", "--nocron", "--noprofile", "--home", acmeHome, "--config-home", acmeHome)
	cmd.Env = environmentWithHome(filepath.Dir(acmeHome))
	output, err := cmd.CombinedOutput()
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("acme.sh installation timed out")
		}
		return fmt.Errorf("acme.sh installation failed: %s", summarizeInstallerOutput(output))
	}
	if _, err = os.Stat(filepath.Join(acmeHome, "acme.sh")); err != nil {
		return fmt.Errorf("acme.sh installer completed but the executable was not found at %s: %s", filepath.Join(acmeHome, "acme.sh"), summarizeInstallerOutput(output))
	}
	return nil
}

func summarizeInstallerOutput(output []byte) string {
	const maxOutput = 4096
	if len(output) > maxOutput {
		output = append([]byte("... "), output[len(output)-maxOutput:]...)
	}
	return strings.TrimSpace(string(output))
}

func acmeHomeOwner(acmeHome string) (string, error) {
	if filepath.Base(acmeHome) == ".acme.sh" {
		return filepath.Dir(acmeHome), nil
	}
	return currentHomeDir()
}

func environmentWithHome(home string) []string {
	env := os.Environ()
	for i, value := range env {
		if strings.HasPrefix(value, "HOME=") {
			env[i] = "HOME=" + home
			return env
		}
	}
	return append(env, "HOME="+home)
}

// systemd services may start with HOME unset. Prefer the process environment,
// then resolve the service account's home from the OS user database.
func currentHomeDir() (string, error) {
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return home, nil
	}
	current, err := user.Current()
	if err == nil && strings.TrimSpace(current.HomeDir) != "" {
		return current.HomeDir, nil
	}
	if err != nil {
		return "", fmt.Errorf("unable to determine service user's home directory: %w", err)
	}
	return "", fmt.Errorf("unable to determine service user's home directory")
}

// If S-UI's configured certificate already lives below an acme.sh directory,
// use that exact ACME home instead of assuming the service account owns it.
func acmeHomeFromPath(paths ...string) string {
	for _, path := range paths {
		if path == "" {
			continue
		}
		current := filepath.Clean(path)
		for {
			if filepath.Base(current) == ".acme.sh" {
				return current
			}
			parent := filepath.Dir(current)
			if parent == current {
				break
			}
			current = parent
		}
	}
	return ""
}

func pathEqual(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aAbs, errA := filepath.Abs(a)
	bAbs, errB := filepath.Abs(b)
	return errA == nil && errB == nil && filepath.Clean(aAbs) == filepath.Clean(bAbs)
}

func pathWithin(path, dir string) bool {
	pathAbs, errA := filepath.Abs(path)
	dirAbs, errB := filepath.Abs(dir)
	if errA != nil || errB != nil {
		return false
	}
	rel, err := filepath.Rel(dirAbs, pathAbs)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
