package service

import (
	"bufio"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const certificateRenewBeforeDays = 7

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
		if err := runACME("--install-cronjob"); err != nil {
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
			if err := runACME("--install-cronjob"); err != nil {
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
		if err := runACME(args...); err != nil {
			return status, err
		}
	}
	return GetCertificateStatus(), nil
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
		home, err := currentHomeDir()
		if err != nil {
			return nil, err
		}
		acmeHome = filepath.Join(home, ".acme.sh")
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
		"Le_RenewalDays":      "-7",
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

func runACME(args ...string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("automatic certificate renewal is supported on Linux only")
	}
	home, err := currentHomeDir()
	if err != nil {
		return err
	}
	binary := filepath.Join(home, ".acme.sh", "acme.sh")
	if _, err = os.Stat(binary); err != nil {
		binary, err = exec.LookPath("acme.sh")
		if err != nil {
			return fmt.Errorf("acme.sh is not installed")
		}
	}
	cmd := exec.Command(binary, args...)
	if _, err = cmd.CombinedOutput(); err != nil {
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
	home, err := currentHomeDir()
	if err != nil {
		return err
	}
	binary := filepath.Join(home, ".acme.sh", "acme.sh")
	if _, err := os.Stat(binary); err != nil {
		binary, err = exec.LookPath("acme.sh")
		if err != nil {
			return fmt.Errorf("acme.sh is not installed")
		}
	}
	cmd := exec.Command(binary, args...)
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 2 {
			return nil // acme.sh: renewal is not due yet
		}
		return fmt.Errorf("acme.sh renewal failed; check its log for details")
	}
	return nil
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
