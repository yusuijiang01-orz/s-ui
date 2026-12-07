package service

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alireza0/s-ui/core"
	"github.com/alireza0/s-ui/logger"
	psnet "github.com/shirou/gopsutil/v4/net"
)

const trafficGB = int64(1_000_000_000)

type trafficUsageState struct {
	Initialized bool   `json:"initialized"`
	Interface   string `json:"interface"`
	LastRX      uint64 `json:"lastRx"`
	LastTX      uint64 `json:"lastTx"`
	UsedBytes   int64  `json:"usedBytes"`
	LastReset   int64  `json:"lastReset"`
	NextReset   int64  `json:"nextReset"`
	ResetMode   string `json:"resetMode"`
	ResetCron   string `json:"resetCron"`
}

type TrafficGuardStatus struct {
	Enabled       bool   `json:"enabled"`
	Interface     string `json:"interface"`
	UsedBytes     int64  `json:"usedBytes"`
	QuotaBytes    int64  `json:"quotaBytes"`
	ThrottleBytes int64  `json:"throttleBytes"`
	StopBytes     int64  `json:"stopBytes"`
	RateMbps      int64  `json:"rateMbps"`
	ResetMode     string `json:"resetMode"`
	LastReset     int64  `json:"lastReset"`
	NextReset     int64  `json:"nextReset"`
	State         string `json:"state"`
	Error         string `json:"error,omitempty"`
}

// TrafficGuard samples a host interface and applies limits only to connections
// routed by sing-box. S-UI's panel remains available when proxy traffic stops.
type TrafficGuard struct {
	SettingService
	runMu  sync.Mutex
	mu     sync.RWMutex
	status TrafficGuardStatus
}

var defaultTrafficGuard = &TrafficGuard{}

func RunTrafficGuard() { defaultTrafficGuard.Run() }

func GetTrafficGuardStatus() TrafficGuardStatus {
	defaultTrafficGuard.mu.RLock()
	defer defaultTrafficGuard.mu.RUnlock()
	return defaultTrafficGuard.status
}

func (g *TrafficGuard) Run() {
	g.runMu.Lock()
	defer g.runMu.Unlock()
	g.runLocked()
}

func (g *TrafficGuard) runLocked() {
	settings, err := g.GetAllSetting()
	if err != nil {
		g.setError(err)
		return
	}
	enabled, _ := strconv.ParseBool((*settings)["trafficGuardEnabled"])
	if !enabled {
		core.SetProxyTrafficPolicy(0, false)
		g.mu.Lock()
		g.status = TrafficGuardStatus{State: "disabled"}
		g.mu.Unlock()
		return
	}
	if runtime.GOOS != "linux" {
		g.setError(fmt.Errorf("host traffic monitoring is supported on Linux only"))
		return
	}

	iface := (*settings)["trafficGuardInterface"]
	if iface == "" || iface == "auto" {
		iface, err = defaultRouteInterface()
		if err != nil {
			g.setError(err)
			return
		}
	}
	rx, tx, err := interfaceBytes(iface)
	if err != nil {
		g.setError(err)
		return
	}
	loc, err := g.GetTimeLocation()
	if err != nil {
		g.setError(err)
		return
	}

	state := trafficUsageState{}
	stateText, err := g.getString("trafficGuardState")
	if err != nil {
		g.setError(err)
		return
	}
	if stateText != "" {
		if err = json.Unmarshal([]byte(stateText), &state); err != nil {
			g.setError(fmt.Errorf("decode saved traffic state: %w", err))
			return
		}
	}
	now := time.Now().In(loc)
	mode := (*settings)["trafficResetMode"]
	if mode != "custom" {
		mode = "monthly"
	}
	resetCron := strings.TrimSpace((*settings)["trafficResetCron"])
	if resetCron == "" {
		resetCron = "0 0 1 * *"
	}

	if !state.Initialized {
		state = trafficUsageState{
			Initialized: true,
			Interface:   iface,
			LastRX:      rx,
			LastTX:      tx,
			LastReset:   now.Unix(),
			ResetMode:   mode,
			ResetCron:   resetCron,
		}
		state.NextReset, err = nextTrafficReset(mode, resetCron, now)
		if err != nil {
			g.setError(err)
			return
		}
	} else {
		if state.Interface == iface {
			state.UsedBytes += counterDelta(rx, state.LastRX)
			state.UsedBytes += counterDelta(tx, state.LastTX)
		}
		state.Interface = iface
		state.LastRX = rx
		state.LastTX = tx
		if state.ResetMode != mode || state.ResetCron != resetCron || state.NextReset == 0 {
			state.NextReset, err = nextTrafficReset(mode, resetCron, now)
			if err != nil {
				g.setError(err)
				return
			}
			state.ResetMode = mode
			state.ResetCron = resetCron
		}
		if now.Unix() >= state.NextReset {
			state.UsedBytes = 0
			for state.NextReset <= now.Unix() {
				state.LastReset = state.NextReset
				state.NextReset, err = nextTrafficReset(mode, resetCron, time.Unix(state.NextReset, 0).In(loc))
				if err != nil {
					g.setError(err)
					return
				}
			}
		}
	}

	quota := parseTrafficGB((*settings)["trafficQuotaGB"], 500)
	throttle := parseTrafficGB((*settings)["trafficThrottleGB"], 400)
	stop := parseTrafficGB((*settings)["trafficStopGB"], 490)
	rateMbps := parseTrafficInt((*settings)["trafficRateMbps"], 10)
	stopped := state.UsedBytes >= stop
	rateBytes := int64(0)
	stateName := "normal"
	if state.UsedBytes >= throttle {
		rateBytes = rateMbps * 1_000_000 / 8
		stateName = "throttled"
	}
	if stopped {
		rateBytes = 0
		stateName = "stopped"
	}
	core.SetProxyTrafficPolicy(rateBytes, stopped)

	stateData, err := json.Marshal(state)
	if err != nil {
		g.setError(err)
		return
	}
	if err = g.saveSetting("trafficGuardState", string(stateData)); err != nil {
		g.setError(err)
		return
	}
	status := TrafficGuardStatus{
		Enabled:       true,
		Interface:     iface,
		UsedBytes:     state.UsedBytes,
		QuotaBytes:    quota,
		ThrottleBytes: throttle,
		StopBytes:     stop,
		RateMbps:      rateMbps,
		ResetMode:     mode,
		LastReset:     state.LastReset,
		NextReset:     state.NextReset,
		State:         stateName,
	}
	g.mu.Lock()
	g.status = status
	g.mu.Unlock()
}

func CalibrateTrafficGuardUsage(usedBytes int64) error {
	return defaultTrafficGuard.CalibrateUsedBytes(usedBytes)
}

// CalibrateUsedBytes replaces the current period's total and synchronizes the
// interface counters so only traffic after calibration is added to it.
func (g *TrafficGuard) CalibrateUsedBytes(usedBytes int64) error {
	if usedBytes < 0 {
		return fmt.Errorf("used traffic cannot be negative")
	}
	g.runMu.Lock()
	defer g.runMu.Unlock()

	settings, err := g.GetAllSetting()
	if err != nil {
		return err
	}
	enabled, _ := strconv.ParseBool((*settings)["trafficGuardEnabled"])
	if !enabled {
		return fmt.Errorf("enable traffic protection before calibrating usage")
	}

	// Bring the saved RX/TX counters current first. The lock prevents the
	// periodic sampler from racing the manual correction.
	g.runLocked()
	status := GetTrafficGuardStatus()
	if status.Error != "" {
		return fmt.Errorf("cannot sample traffic before calibration: %s", status.Error)
	}
	if !status.Enabled {
		return fmt.Errorf("traffic protection is not active")
	}

	stateText, err := g.getString("trafficGuardState")
	if err != nil {
		return err
	}
	var state trafficUsageState
	if err = json.Unmarshal([]byte(stateText), &state); err != nil {
		return fmt.Errorf("decode saved traffic state: %w", err)
	}
	if !state.Initialized {
		return fmt.Errorf("traffic counters are not initialized yet; refresh and try again")
	}
	state.UsedBytes = usedBytes
	stateData, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err = g.saveSetting("trafficGuardState", string(stateData)); err != nil {
		return err
	}

	// Recalculate throttling/stopping immediately using the corrected total.
	g.runLocked()
	status = GetTrafficGuardStatus()
	if status.Error != "" {
		return fmt.Errorf("traffic usage was calibrated but policy refresh failed: %s", status.Error)
	}
	return nil
}

func (g *TrafficGuard) setError(err error) {
	logger.Warning("traffic guard: ", err)
	g.mu.Lock()
	g.status.Error = err.Error()
	if g.status.State == "" {
		g.status.State = "error"
	}
	g.mu.Unlock()
}

func parseTrafficInt(value string, fallback int64) int64 {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 0 {
		return fallback
	}
	return parsed
}

func parseTrafficGB(value string, fallback int64) int64 {
	return parseTrafficInt(value, fallback) * trafficGB
}

func counterDelta(current, previous uint64) int64 {
	if current >= previous {
		return int64(current - previous)
	}
	// Interface counters can restart after a reboot or link recreation.
	return int64(current)
}

func interfaceBytes(name string) (uint64, uint64, error) {
	counters, err := psnet.IOCounters(true)
	if err != nil {
		return 0, 0, err
	}
	for _, counter := range counters {
		if counter.Name == name {
			return counter.BytesRecv, counter.BytesSent, nil
		}
	}
	return 0, 0, fmt.Errorf("network interface %q is not available", name)
}

func defaultRouteInterface() (string, error) {
	data, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[1] == "00000000" {
			flags, parseErr := strconv.ParseUint(fields[3], 16, 32)
			if parseErr == nil && flags&1 != 0 {
				return fields[0], nil
			}
		}
	}
	data, err = os.ReadFile("/proc/net/ipv6_route")
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 10 && strings.Trim(fields[0], "0") == "" && fields[1] == "00" {
				return fields[9], nil
			}
		}
	}
	return "", fmt.Errorf("could not find a default route; select the interface in Settings")
}

func nextTrafficReset(mode, expression string, now time.Time) (int64, error) {
	if mode != "custom" {
		location := now.Location()
		return time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, location).Unix(), nil
	}
	schedule, err := CronParser.Parse(expression)
	if err != nil {
		return 0, fmt.Errorf("invalid custom traffic reset schedule: %w", err)
	}
	return schedule.Next(now).Unix(), nil
}
