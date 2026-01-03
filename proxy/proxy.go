package proxy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"vzdh-automation-scheduler/types"
)

// Get preferred outbound ip of this machine
func GetOutboundIP() string {
    conn, err := net.Dial("udp", "8.8.8.8:80")
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    localAddr := conn.LocalAddr().(*net.UDPAddr)

    return string(localAddr.IP.To4())
}

func sanitizeCaps(body []byte, forcedUDID string) []byte {
	var payload map[string]any

	if err := json.Unmarshal(body, &payload); err != nil {
		return body
	}

	caps, ok := payload["capabilities"].(map[string]any)
	if !ok {
		return body
	}

	always, ok := caps["alwaysMatch"].(map[string]any)
	if !ok {
		always = map[string]any{}
		caps["alwaysMatch"] = always
	}

	// 🔒 Enforce UDID
	delete(always, "appium:udid")
	always["appium:udid"] = forcedUDID

	payload["capabilities"] = caps

	out, err := json.Marshal(payload)
	if err != nil {
		return body
	}

	return out
}

func proxyHandler(d types.Device) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		targetURL :=
			"http://127.0.0.1:" +
				strconv.Itoa(d.AppiumPort) +
				r.URL.RequestURI()

		body, _ := io.ReadAll(r.Body)

		if r.Method == http.MethodPost && r.URL.Path == "/session" {
			body = sanitizeCaps(body, d.UDID)
		}

		req, err := http.NewRequestWithContext(
			r.Context(),
			r.Method,
			targetURL,
			bytes.NewReader(body),
		)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		req.Header = r.Header.Clone()
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, err.Error(), 502)
			return
		}
		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
	}
}



func StartReverseProxy(d types.Device, debug bool) {
	fmt.Printf(
		"Starting reverse proxy for %s at port: %d\n",
		d.UDID,
		d.ExposedPort,
	)

	go func(dev types.Device) {
		err := http.ListenAndServe(
			":"+strconv.FormatInt(int64(dev.ExposedPort), 10),
			proxyHandler(dev),
		)
		if err != nil {
			log.Printf("Proxy for %s stopped: %v", dev.UDID, err)
		}
	}(d)
}
