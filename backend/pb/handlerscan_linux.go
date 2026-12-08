//go:build linux

package pb

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/seriousm4x/upsnap/networking"
)

func HandlerScan(e *core.RequestEvent) error {
	nmap, err := exec.LookPath("nmap")
	if err != nil {
		return apis.NewBadRequestError(err.Error(), nil)
	}

	scanRange, ipNet, err := prepareScanRange(e)
	if err != nil {
		return err
	}

	timeout := os.Getenv("UPSNAP_SCAN_TIMEOUT")
	if timeout == "" {
		timeout = "500ms"
	}

	var cmdOutput []byte
	err = networking.WithNetRawCap(true, func() error {
		ctx, cancel := context.WithTimeout(e.Request.Context(), 60*time.Second)
		defer cancel()

		cmd := exec.CommandContext(ctx, nmap, "-sn", "-oX", "-", scanRange, "--host-timeout", timeout, "--privileged")
		var runErr error
		cmdOutput, runErr = cmd.Output()
		return runErr
	})
	if err != nil {
		return err
	}

	res, err := buildScanResponse(cmdOutput, ipNet)
	if err != nil {
		return err
	}

	return e.JSON(http.StatusOK, res)
}
