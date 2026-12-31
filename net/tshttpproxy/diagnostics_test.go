// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package tshttpproxy

import (
	"bytes"
	"log"
	"net/http"
	"strings"
	"testing"
)

func TestProxyDiagnostics(t *testing.T) {
	var logs bytes.Buffer
	old := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(old)
	oldConfig, oldFunc := config, proxyFunc
	config, proxyFunc = nil, nil
	defer func() { config, proxyFunc = oldConfig, oldFunc }()
	t.Setenv("HTTPS_PROXY", "http://example:fake-secret@proxy.invalid")
	t.Setenv("NO_PROXY", "")
	t.Setenv("no_proxy", "")
	t.Setenv("TS_DEBUG_FAKE_PROXY_AUTH", "")
	req, err := http.NewRequest("GET", "https://target.invalid", nil)
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := ProxyFromEnvironment(req)
	if err != nil || proxy == nil || proxy.Host != "proxy.invalid" {
		t.Fatal("proxy selection failed")
	}
	tr := new(http.Transport)
	SetTransportGetProxyConnectHeader(tr)
	head, err := tr.GetProxyConnectHeader(t.Context(), proxy, req.Host)
	if err != nil || head.Get(proxyAuthHeader) == "" {
		t.Fatal("missing proxy authorization")
	}
	req.Header = head
	if err := tr.OnProxyConnectResponse(t.Context(), proxy, req, &http.Response{StatusCode: 200}); err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{"proxy.invalid", "target.invalid", "fake-secret", "Basic "} {
		if strings.Contains(logs.String(), needle) {
			t.Fatal("proxy diagnostics exposed request details")
		}
	}
}
