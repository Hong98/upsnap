//go:build linux

package networking

import "kernel.org/pub/linux/libs/security/libcap/cap"

// keep unused import avoided: cap logic lives in cap_linux.go
var _ = cap.NET_RAW

func NmapScan(scanRange string) (Nmaprun, error) {
	var res Nmaprun
	err := WithNetRawCap(true, func() error {
		var scanErr error
		res, scanErr = runNmap(scanRange)
		return scanErr
	})
	return res, err
}
