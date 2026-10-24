package cmd

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// authHeader matches defaultAuthHeaderField in the server middleware.
const authHeader = "X-Nelvana-Token"

var userAgent = "nelvanactl/" + version + " (" + gitSHA + ")"

// API paths, mirroring the server's controllers package.
const (
	basePath  = "/api/v1"
	adminPath = basePath + "/admin"
	healthURI = "/healthz"
)

// client is a small wrapper around net/http for the nelvana API.
type client struct {
	hc     *http.Client
	server string
	token  string
}

// apiError is returned for any non 2xx response.
type apiError struct {
	Status int
	Body   string
}

func (e *apiError) Error() string {
	msg := strings.TrimSpace(e.Body)

	// the web handlers reply with {"error": "..."}
	var v struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(msg), &v) == nil && v.Error != "" {
		msg = v.Error
	}

	s := fmt.Sprintf("%d %s", e.Status, http.StatusText(e.Status))
	if msg != "" {
		s += ": " + msg
	}

	switch e.Status {
	case http.StatusUnauthorized:
		s += " (check --token, " + envToken + " or `nelvanactl configure`)"
	}

	return s
}

// newClient builds a client from the resolved global flags. When auth is
// true a token is required.
func newClient(auth bool) (*client, error) {
	if auth && global.token == "" {
		return nil, errors.New("no token: use --token, " + envToken + " or `nelvanactl configure`")
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: global.insecure, //nolint:gosec // opt-in flag
	}

	if global.caCert != "" {
		pem, err := os.ReadFile(global.caCert)
		if err != nil {
			return nil, err
		}

		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("no certificates found in %s",
				global.caCert)
		}
		tr.TLSClientConfig.RootCAs = pool
	}

	return &client{
		hc: &http.Client{
			Transport: tr,
			Timeout:   global.timeout,
		},
		server: strings.TrimRight(global.server, "/"),
		token:  global.token,
	}, nil
}

// do sends a request and returns the response body. A non nil body is sent
// as JSON.
func (c *client) do(method, path string, body any) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rdr = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.server+path, rdr)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set(authHeader, c.token)
	}

	resp, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &apiError{Status: resp.StatusCode, Body: string(data)}
	}

	return data, nil
}
