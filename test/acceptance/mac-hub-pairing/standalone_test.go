// Copyright 2026 Ignasi Barrera
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package machubpairing_test

import (
	"net"
	"net/netip"
	"slices"
	"strconv"
	"testing"

	"github.com/nacx/dayplan/internal/synclink"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-31: a fresh dayplan-sync prints a setup link (on start and from `setup-code`) with its
// addresses (the host's non-loopback addresses with the listen port, and the --address values),
// its fingerprint and the setup code, and no key; once a device is registered it prints none.
func TestAC31_StandaloneSetupLink(t *testing.T) {
	port := freePort(t)
	env, dir := isolated(t), t.TempDir()
	const manual = "sync.example.com:8443"
	s := startCLI(t, env, port, "--data", dir, "--address", manual)
	code := normCode(s.wait(t, s.stdout, setupLine)[1])
	text := s.wait(t, s.stdout, setupLink)[0]

	l, err := synclink.Parse(text)
	if err != nil {
		t.Fatalf("the printed setup link %q doesn't parse: %v", text, err)
	}
	if l.Kind != synclink.KindSetup || l.Fingerprint != s.Fingerprint || l.Code != code || l.Key != nil {
		t.Errorf("setup link: kind %v, fingerprint %s, code %s, key %d bytes; want a setup link for %s with code %s and no key",
			l.Kind, l.Fingerprint, l.Code, len(l.Key), s.Fingerprint, code)
	}
	if !slices.Contains(l.Addresses, manual) {
		t.Errorf("setup link addresses %q lack the --address %s", l.Addresses, manual)
	}
	for _, a := range l.Addresses {
		if a == manual {
			continue
		}
		host, p, err := net.SplitHostPort(a)
		ip, perr := netip.ParseAddr(host)
		if err != nil || p != strconv.Itoa(port) || perr != nil || ip.IsLoopback() {
			t.Errorf("setup link address %q, want a non-loopback host address with the listen port %d", a, port)
		}
	}

	out, errOut, exit := runCLI(t, env, "setup-code", "--data", dir)
	if exit != 0 {
		t.Fatalf("dayplan-sync setup-code exited %d\nstdout:\n%s\nstderr:\n%s", exit, out, errOut)
	}
	m := setupLink.FindString(out)
	if m == "" {
		t.Fatalf("dayplan-sync setup-code printed no setup link:\n%s", out)
	}
	reissued, err := synclink.Parse(m)
	if err != nil {
		t.Fatalf("the setup link from setup-code %q doesn't parse: %v", m, err)
	}
	if reissued.Kind != synclink.KindSetup || reissued.Fingerprint != s.Fingerprint || reissued.Key != nil || reissued.Code == l.Code {
		t.Errorf("setup-code's link: kind %v, fingerprint %s, key %d bytes, code %s; want a new setup link for %s with no key",
			reissued.Kind, reissued.Fingerprint, len(reissued.Key), reissued.Code, s.Fingerprint)
	}
	harness.SyncPair(t, harness.SyncClient("https://"+s.Addr, s.Fingerprint, ""), reissued.Code, "laptop")
	s.stop(t)

	again := startCLI(t, env, freePort(t), "--data", dir)
	if stdout := again.stop(t); setupLink.MatchString(stdout) {
		t.Errorf("a worker with a registered device printed a setup link:\n%s", stdout)
	}
	if out, _, exit := runCLI(t, env, "setup-code", "--data", dir); exit == 0 || setupLink.MatchString(out) {
		t.Errorf("dayplan-sync setup-code with a registered device exited %d, printing %q", exit, out)
	}
}
