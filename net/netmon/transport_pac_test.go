// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package netmon

import (
	"net/http"
	"net/url"
	"testing"

	"tailscale.com/feature"
	"tailscale.com/feature/buildfeatures"
	"tailscale.com/util/eventbus"
)

func TestTransportPAC(t *testing.T) {
	if !buildfeatures.HasUseProxy {
		t.Skip("compiled without proxy support")
	}
	if feature.HookProxyFromEnvironment.IsSet() {
		t.Fatal("unexpected resolver in netmon tests")
	}
	old := getPAC
	defer func() { getPAC = old }()
	calls := 0
	pac := "http://pac.invalid/proxy.pac"
	getPAC = func() string { calls++; return pac }
	if s := NewStatic().InterfaceState(); !s.AnyInterfaceUp() {
		t.Skip("no network")
	} else if s.PAC != pac || calls != 1 {
		t.Fatal("generic monitor lost PAC")
	}
	if s := NewStaticForTransport().InterfaceState(); s.PAC != "" || calls != 1 {
		t.Fatal("unnecessary transport WPAD")
	}
	bus := eventbus.New()
	defer bus.Close()
	mon, err := NewForTransport(bus, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	defer mon.Close()
	if mon.InterfaceState().PAC != "" || calls != 1 {
		t.Fatal("live transport ran WPAD")
	}
	var proxy *url.URL
	restore := feature.HookProxyFromEnvironment.SetForTest(func(*http.Request) (*url.URL, error) { return proxy, nil })
	defer restore()
	a, err := mon.interfaceStateUncached()
	if err != nil || a.PAC != pac || calls != 2 {
		t.Fatal("resolver returning DIRECT must still detect PAC")
	}
	pac = ""
	b, err := mon.interfaceStateUncached()
	if err != nil || b.PAC != "" || calls != 3 {
		t.Fatal("stale PAC")
	}
	delta, err := NewChangeDelta(a, b, 0, false)
	if err != nil || !delta.HasPACOrProxyConfigChanged {
		t.Fatal("missed PAC removal")
	}
	proxy = &url.URL{Scheme: "http", Host: "proxy.invalid"}
	if s := NewStaticForTransport().InterfaceState(); s.HTTPProxy != proxy.String() || calls != 4 {
		t.Fatal("lost proxy")
	}
}
