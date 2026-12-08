//go:build linux

package networking

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	probing "github.com/prometheus-community/pro-bing"
)

func PingDevice(device *core.Record) (bool, error) {
	ping_cmd := device.GetString("ping_cmd")
	if ping_cmd == "" {
		ip, err := ResolveToIPAddr(device.GetString("ip"))
		if err != nil {
			return false, err
		}
		if ip == "" {
			return false, nil
		}
		pinger, err := probing.NewPinger(ip)
		if err != nil {
			return false, err
		}
		pinger.Count = 1
		pinger.Timeout = 500 * time.Millisecond

		privileged := true
		privilegedEnv := os.Getenv("UPSNAP_PING_PRIVILEGED")
		if privilegedEnv != "" {
			privileged, err = strconv.ParseBool(privilegedEnv)
			if err != nil {
				privileged = false
			}
		}
		pinger.SetPrivileged(privileged)

		if privileged {
			err = WithNetRawCap(false, pinger.Run)
		} else {
			err = pinger.Run()
		}
		if err != nil {
			if isNoRouteOrDownError(err) {
				return false, nil
			}
			return false, err
		}
		stats := pinger.Statistics()
		return stats.PacketLoss == 0, nil
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		cmd := exec.CommandContext(ctx, "/bin/sh", "-c", ping_cmd)
		err := cmd.Run()

		if err != nil {
			if _, ok := err.(*exec.ExitError); ok || ctx.Err() == context.DeadlineExceeded {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
}
