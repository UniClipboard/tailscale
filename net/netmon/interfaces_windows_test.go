// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package netmon

import (
	"net"
	"reflect"
	"testing"
)

func BenchmarkGetPACWindows(b *testing.B) {
	b.ReportAllocs()
	for i := range b.N {
		v := getPACWindows()
		if i == 0 {
			b.Logf("Got: %q", v)
		}
	}
}

func TestWindowsAddressReader(t *testing.T) {
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	read := windowsAddressReader()
	for i := range ifaces {
		iface := Interface{Interface: &ifaces[i]}
		want, err := iface.Addrs()
		if err != nil {
			t.Fatal(err)
		}
		got, err := read(iface)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			// Addresses can legitimately change during enumeration.
			again, err := iface.Addrs()
			if err != nil || !reflect.DeepEqual(again, want) {
				t.Skip("network changed during test")
			}
			t.Errorf("address mismatch for interface %d (counts %d and %d)", i, len(got), len(want))
		}
		iface.AltAddrs = []net.Addr{}
		if got, err := read(iface); err != nil || got == nil || len(got) != 0 {
			t.Fatal("lost address override")
		}
	}
}

func BenchmarkWindowsInterfaceAddresses(b *testing.B) {
	list, err := net.Interfaces()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for range b.N {
		read := windowsAddressReader()
		for i := range list {
			if _, err := read(Interface{Interface: &list[i]}); err != nil {
				b.Fatal(err)
			}
		}
	}
}
