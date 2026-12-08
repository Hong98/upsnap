package networking

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/seriousm4x/upsnap/logging"
)

type SolResponse struct {
	Message string `json:"message"`
}

var solHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
}

func SleepDevice(app core.App, device *core.Record) (SolResponse, error) {
	logging.Logger(app).Info("Sleep triggered", "device", device.GetString("name"))

	var solResp SolResponse

	deviceIP, err := ResolveToIPAddr(device.GetString("ip"))
	if err != nil || deviceIP == "" {
		return solResp, fmt.Errorf("Unable to resolve %s to an IP address: %w", device.GetString("ip"), err)
	}

	targetURL := (&url.URL{
		Scheme:   "http",
		Host:     net.JoinHostPort(deviceIP, strconv.Itoa(device.GetInt("sol_port"))),
		Path:     "/sleep",
		RawQuery: "format=JSON",
	}).String()

	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return solResp, err
	}
	if device.GetBool("sol_auth") {
		req.SetBasicAuth(device.GetString("sol_user"), device.GetString("sol_password"))
	}

	resp, err := solHTTPClient.Do(req)
	if err != nil {
		return solResp, fmt.Errorf("sleep request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return solResp, err
		}

		if err := json.Unmarshal(body, &solResp); err != nil {
			return solResp, err
		}

		return solResp, errors.New("status code was not 200")
	}

	return solResp, nil
}
