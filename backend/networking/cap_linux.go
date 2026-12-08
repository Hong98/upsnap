//go:build linux

package networking

import (
	"fmt"
	"sync"

	"kernel.org/pub/linux/libs/security/libcap/cap"
)

var capMu sync.Mutex

// WithNetRawCap serializes raising CAP_NET_RAW (and optionally ambient) for
// privileged ICMP/nmap operations and restores the process capabilities afterward.
func WithNetRawCap(ambient bool, fn func() error) error {
	capMu.Lock()
	defer capMu.Unlock()

	orig := cap.GetProc()
	defer orig.SetProc()

	c, err := orig.Dup()
	if err != nil {
		return fmt.Errorf("failed to dup existing capabilities: %v", err)
	}

	if on, _ := c.GetFlag(cap.Permitted, cap.NET_RAW); !on {
		return fmt.Errorf("CAP_NET_RAW capability not permitted")
	}

	if err := c.SetFlag(cap.Effective, true, cap.NET_RAW); err != nil {
		return fmt.Errorf("unable to set NET_RAW capability effective")
	}

	if ambient {
		if err := c.SetFlag(cap.Inheritable, true, cap.NET_RAW); err != nil {
			return fmt.Errorf("unable to set NET_RAW capability inheritable")
		}
	}

	if err := c.SetProc(); err != nil {
		return fmt.Errorf("unable to raise NET_RAW capability")
	}

	if ambient {
		if err := cap.SetAmbient(true, cap.NET_RAW); err != nil {
			return fmt.Errorf("unable to set NET_RAW capability ambient")
		}
	}

	return fn()
}
