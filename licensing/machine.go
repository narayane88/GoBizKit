package licensing

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
)

// MachineID returns a deterministic, zero-CGo hardware fingerprint formatted as
// "BF-XXXX-XXXX-XXXX-XXXX" derived from the OS machine identifier (or MAC + hostname fallback).
func MachineID() string {
	seed := readOSMachineSeed()
	if seed == "" {
		seed = fallbackHardwareSeed()
	}
	sum := sha256.Sum256([]byte("gobizkit-machine-v1:" + runtime.GOOS + ":" + seed))
	h := strings.ToUpper(hex.EncodeToString(sum[:]))
	return fmt.Sprintf("BF-%s-%s-%s-%s", h[0:4], h[4:8], h[8:12], h[12:16])
}

// Hostname returns the current machine hostname (or "unknown-host" if unavailable).
func Hostname() string {
	h, err := os.Hostname()
	if err != nil || strings.TrimSpace(h) == "" {
		return "unknown-host"
	}
	return strings.TrimSpace(h)
}

func readOSMachineSeed() string {
	switch runtime.GOOS {
	case "windows":
		out, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.Contains(line, "MachineGuid") {
					fields := strings.Fields(line)
					if len(fields) >= 3 {
						return strings.TrimSpace(fields[len(fields)-1])
					}
				}
			}
		}
	case "linux":
		for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
			if data, err := os.ReadFile(p); err == nil {
				if s := strings.TrimSpace(string(data)); s != "" {
					return s
				}
			}
		}
	case "darwin":
		out, err := exec.Command("ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.Contains(line, "IOPlatformUUID") {
					if idx := strings.LastIndex(line, `"`); idx > 0 {
						trimmed := line[:idx]
						if start := strings.LastIndex(trimmed, `"`); start >= 0 {
							return strings.TrimSpace(trimmed[start+1:])
						}
					}
				}
			}
		}
	}
	return ""
}

func fallbackHardwareSeed() string {
	var parts []string
	if h, err := os.Hostname(); err == nil && h != "" {
		parts = append(parts, h)
	}
	if ifaces, err := net.Interfaces(); err == nil {
		var macs []string
		for _, iface := range ifaces {
			if iface.Flags&net.FlagLoopback != 0 || len(iface.HardwareAddr) == 0 {
				continue
			}
			macs = append(macs, iface.HardwareAddr.String())
		}
		sort.Strings(macs)
		if len(macs) > 0 {
			parts = append(parts, macs[0])
		}
	}
	return strings.Join(parts, "|")
}
