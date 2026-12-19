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

//go:build darwin && cgo

package mdns

/*
#cgo LDFLAGS: -framework SystemConfiguration -framework CoreFoundation
#include <dns_sd.h>
#include <stdlib.h>
#include <arpa/inet.h>
#include <netinet/in.h>
#include <string.h>
#include <sys/select.h>
#include <sys/time.h>
#include <SystemConfiguration/SystemConfiguration.h>

// Every call below is synchronous: it starts a dns_sd operation and runs its callbacks on this
// thread (select on the service's socket, then DNSServiceProcessResult) until the operation is
// done or timeout_ms passes. The callbacks write into a context on the caller's stack, which is
// never touched after the call returns: a registration's ref outlives its call, but its results
// are never processed again.

// dp_wait runs ref's callbacks until *done is set or timeout_ms passes. It returns 0, -1 on a
// timeout, or a dns_sd error.
static int dp_wait(DNSServiceRef ref, int *done, int timeout_ms) {
	int fd = DNSServiceRefSockFD(ref);
	if (fd < 0) return kDNSServiceErr_Unknown;
	struct timeval end, now;
	gettimeofday(&end, NULL);
	end.tv_sec += timeout_ms / 1000;
	end.tv_usec += (timeout_ms % 1000) * 1000;
	if (end.tv_usec >= 1000000) { end.tv_sec++; end.tv_usec -= 1000000; }
	while (!*done) {
		gettimeofday(&now, NULL);
		long left = (end.tv_sec - now.tv_sec) * 1000000L + (end.tv_usec - now.tv_usec);
		if (left <= 0) return -1;
		struct timeval tv = { left / 1000000L, left % 1000000L };
		fd_set fds;
		FD_ZERO(&fds);
		FD_SET(fd, &fds);
		int n = select(fd + 1, &fds, NULL, NULL, &tv);
		if (n < 0) return kDNSServiceErr_Unknown;
		if (n == 0) return -1;
		DNSServiceErrorType err = DNSServiceProcessResult(ref);
		if (err != kDNSServiceErr_NoError) return err;
	}
	return 0;
}

// ---- register ----

typedef struct { int done; int err; } dp_reg;

static void dp_reg_cb(DNSServiceRef ref, DNSServiceFlags flags, DNSServiceErrorType err,
		const char *name, const char *type, const char *domain, void *ctx) {
	dp_reg *r = ctx;
	r->err = err;
	r->done = 1;
}

// dp_register registers name on port (host order) with the TXT record bytes, and waits up to
// timeout_ms for the responder to confirm. On success *out holds the ref to deallocate.
static int dp_register(DNSServiceRef *out, const char *name, const char *type, int port,
		const void *txt, int txtlen, int timeout_ms) {
	dp_reg r = {0, 0};
	DNSServiceErrorType err = DNSServiceRegister(out, 0, 0, name, type, NULL, NULL,
		htons((uint16_t)port), (uint16_t)txtlen, txt, dp_reg_cb, &r);
	if (err != kDNSServiceErr_NoError) return err;
	int w = dp_wait(*out, &r.done, timeout_ms);
	if (w > 0 || (w == 0 && r.err != kDNSServiceErr_NoError)) {
		DNSServiceRefDeallocate(*out);
		*out = NULL;
		return w > 0 ? w : r.err;
	}
	return 0; // confirmed, or still pending after the timeout (kept)
}

static void dp_deallocate(DNSServiceRef ref) { if (ref) DNSServiceRefDeallocate(ref); }

// ---- browse ----

#define DP_MAX 32
#define DP_NAME 256

typedef struct {
	int n;
	int err;
	int done;
	int early; // stop at the end of the first batch that found something
	char name[DP_MAX][DP_NAME];
	char type[DP_MAX][DP_NAME];
	char domain[DP_MAX][DP_NAME];
	uint32_t ifindex[DP_MAX];
} dp_browse_t;

static void dp_browse_cb(DNSServiceRef ref, DNSServiceFlags flags, uint32_t ifindex,
		DNSServiceErrorType err, const char *name, const char *type, const char *domain, void *ctx) {
	dp_browse_t *b = ctx;
	if (err != kDNSServiceErr_NoError) { b->err = err; b->done = 1; return; }
	if (!(flags & kDNSServiceFlagsAdd) || b->n >= DP_MAX) return;
	for (int i = 0; i < b->n; i++) {
		if (strcmp(b->name[i], name) == 0 && strcmp(b->domain[i], domain) == 0) return;
	}
	strlcpy(b->name[b->n], name, DP_NAME);
	strlcpy(b->type[b->n], type, DP_NAME);
	strlcpy(b->domain[b->n], domain, DP_NAME);
	b->ifindex[b->n] = ifindex;
	b->n++;
	if (b->early && !(flags & kDNSServiceFlagsMoreComing)) b->done = 1;
}

// dp_browse collects the instances of type seen within timeout_ms, or only the first batch that
// found any when early is set. It returns 0, -1 on a timeout, or an error.
static int dp_browse(dp_browse_t *b, const char *type, int timeout_ms, int early) {
	DNSServiceRef ref;
	memset(b, 0, sizeof(*b));
	b->early = early;
	DNSServiceErrorType err = DNSServiceBrowse(&ref, 0, 0, type, NULL, dp_browse_cb, b);
	if (err != kDNSServiceErr_NoError) return err;
	int w = dp_wait(ref, &b->done, timeout_ms);
	DNSServiceRefDeallocate(ref);
	if (w > 0) return w;
	return b->err;
}

// ---- resolve ----

#define DP_TXT 1024

typedef struct {
	int done;
	int err;
	char host[DP_NAME];
	int port;
	unsigned char txt[DP_TXT];
	int txtlen;
} dp_resolve_t;

static void dp_resolve_cb(DNSServiceRef ref, DNSServiceFlags flags, uint32_t ifindex,
		DNSServiceErrorType err, const char *fullname, const char *host, uint16_t port,
		uint16_t txtlen, const unsigned char *txt, void *ctx) {
	dp_resolve_t *r = ctx;
	r->err = err;
	if (err == kDNSServiceErr_NoError) {
		strlcpy(r->host, host, DP_NAME);
		r->port = ntohs(port);
		r->txtlen = txtlen > DP_TXT ? DP_TXT : txtlen;
		memcpy(r->txt, txt, r->txtlen);
	}
	r->done = 1;
}

// dp_resolve resolves one instance to its host, port and TXT record.
static int dp_resolve(dp_resolve_t *r, uint32_t ifindex, const char *name, const char *type,
		const char *domain, int timeout_ms) {
	DNSServiceRef ref;
	memset(r, 0, sizeof(*r));
	DNSServiceErrorType err = DNSServiceResolve(&ref, 0, ifindex, name, type, domain, dp_resolve_cb, r);
	if (err != kDNSServiceErr_NoError) return err;
	int w = dp_wait(ref, &r->done, timeout_ms);
	DNSServiceRefDeallocate(ref);
	if (w != 0) return w;
	return r->err;
}

// ---- address ----

typedef struct { int done; int err; char addr[INET_ADDRSTRLEN]; } dp_addr_t;

static void dp_addr_cb(DNSServiceRef ref, DNSServiceFlags flags, uint32_t ifindex,
		DNSServiceErrorType err, const char *host, const struct sockaddr *sa, uint32_t ttl, void *ctx) {
	dp_addr_t *a = ctx;
	a->err = err;
	if (err == kDNSServiceErr_NoError && sa && sa->sa_family == AF_INET) {
		inet_ntop(AF_INET, &((const struct sockaddr_in *)sa)->sin_addr, a->addr, sizeof(a->addr));
	}
	a->done = 1;
}

// dp_address looks up host's first IPv4 address.
static int dp_address(dp_addr_t *a, uint32_t ifindex, const char *host, int timeout_ms) {
	DNSServiceRef ref;
	memset(a, 0, sizeof(*a));
	DNSServiceErrorType err = DNSServiceGetAddrInfo(&ref, 0, ifindex, kDNSServiceProtocol_IPv4, host, dp_addr_cb, a);
	if (err != kDNSServiceErr_NoError) return err;
	int w = dp_wait(ref, &a->done, timeout_ms);
	DNSServiceRefDeallocate(ref);
	if (w != 0) return w;
	return a->err;
}

// ---- names ----

// dp_name copies the computer name (which 0) or the local host name (which 1) into buf.
static int dp_name(int which, char *buf, int len) {
	CFStringRef s = which == 0 ? SCDynamicStoreCopyComputerName(NULL, NULL) : SCDynamicStoreCopyLocalHostName(NULL);
	if (!s) return 0;
	Boolean ok = CFStringGetCString(s, buf, len, kCFStringEncodingUTF8);
	CFRelease(s);
	return ok ? 1 : 0;
}
*/
import "C"

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

// registerTimeout bounds the wait for the responder to confirm a registration; resolveTimeout
// each resolve and address lookup of a found instance.
const (
	registerTimeout = 3 * time.Second
	resolveTimeout  = time.Second
)

// The TXT keys a worker advertises (synchub's TXT record).
const (
	txtWorkerID    = "id"
	txtFingerprint = "fp"
)

// discoverTimeout bounds a Discover browse (syncclient.DiscoveryTimeout).
const discoverTimeout = 3 * time.Second

// dnsError is a dns_sd error code.
type dnsError int

func (e dnsError) Error() string {
	switch int(e) {
	case -1:
		return "mdns: timed out"
	case int(C.kDNSServiceErr_PolicyDenied):
		return "mdns: local network access denied"
	case int(C.kDNSServiceErr_ServiceNotRunning):
		return "mdns: the mDNS responder isn't running"
	}
	return "mdns: dns_sd error " + strconv.Itoa(int(e))
}

// Advertise registers s with the system responder until stop is called or ctx ends. It waits
// up to a few seconds for the responder to confirm; a registration still pending then is kept.
func (r *Responder) Advertise(ctx context.Context, s Service) (func(), error) {
	txt, err := encodeTXT(s.TXT)
	if err != nil {
		return nil, err
	}
	name := C.CString(s.Instance)
	defer C.free(unsafe.Pointer(name))
	typ := C.CString(ServiceType)
	defer C.free(unsafe.Pointer(typ))
	var ref C.DNSServiceRef
	var txtp unsafe.Pointer
	if len(txt) > 0 {
		txtp = C.CBytes(txt)
		defer C.free(txtp)
	}
	if code := C.dp_register(&ref, name, typ, C.int(s.Port), txtp, C.int(len(txt)), C.int(registerTimeout.Milliseconds())); code != 0 {
		return nil, fmt.Errorf("advertise %q: %w", s.Instance, dnsError(code))
	}
	var once sync.Once
	done := make(chan struct{})
	stop := func() {
		once.Do(func() {
			close(done)
			C.dp_deallocate(ref)
		})
	}
	go func() {
		select {
		case <-ctx.Done():
			stop()
		case <-done:
		}
	}()
	r.log.Debug("mdns: advertising", "instance", s.Instance, "port", s.Port)
	return stop, nil
}

// Browse looks for workers for up to timeout and returns those found, resolved to their TXT
// record and https URLs. Instances that don't resolve are left out. Under a ctx deadline it browses
// for at most half the time left, keeping the rest to resolve what it found, so it returns its
// results by the deadline.
func (r *Responder) Browse(ctx context.Context, timeout time.Duration) ([]Found, error) {
	return r.browse(ctx, timeout, false)
}

// minBrowse is the shortest browse worth starting.
const minBrowse = 100 * time.Millisecond

// browse is Browse; early stops at the end of the first batch that found something (Discover:
// the hub the caller is looking for answers from the responder's cache or at once).
func (r *Responder) browse(ctx context.Context, timeout time.Duration, early bool) ([]Found, error) {
	end := time.Now().Add(timeout + maxInstances*2*resolveTimeout)
	if d, ok := ctx.Deadline(); ok {
		end = d
		timeout = min(timeout, time.Until(d)/2)
	}
	if timeout < minBrowse {
		return nil, ctx.Err()
	}
	typ := C.CString(ServiceType)
	defer C.free(unsafe.Pointer(typ))
	b := (*C.dp_browse_t)(C.calloc(1, C.sizeof_dp_browse_t))
	defer C.free(unsafe.Pointer(b))
	if code := C.dp_browse(b, typ, C.int(timeout.Milliseconds()), cBool(early)); code != 0 && code != -1 {
		return nil, fmt.Errorf("browse: %w", dnsError(code))
	}
	var found []Found
	for i := range int(b.n) {
		if ctx.Err() != nil || time.Until(end) <= 0 {
			break
		}
		f, err := resolve(b.ifindex[i], &b.name[i], &b._type[i], &b.domain[i], end)
		if err != nil {
			r.log.Debug("mdns: resolve", "error", err)
			continue
		}
		found = append(found, f)
	}
	return found, nil
}

// maxInstances is how many instances a browse keeps (DP_MAX).
const maxInstances = C.DP_MAX

// cBool is b as a C int.
func cBool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

// step is how long one resolve step may take before end: resolveTimeout, or less near end.
func step(end time.Time) C.int {
	return C.int(max(min(resolveTimeout, time.Until(end)), time.Millisecond).Milliseconds())
}

// resolve turns a browsed instance into a Found.
func resolve(ifindex C.uint32_t, name, typ, domain *[C.DP_NAME]C.char, end time.Time) (Found, error) {
	rs := (*C.dp_resolve_t)(C.calloc(1, C.sizeof_dp_resolve_t))
	defer C.free(unsafe.Pointer(rs))
	if code := C.dp_resolve(rs, ifindex, &name[0], &typ[0], &domain[0], step(end)); code != 0 {
		return Found{}, dnsError(code)
	}
	txt := decodeTXT(C.GoBytes(unsafe.Pointer(&rs.txt[0]), rs.txtlen))
	host := C.GoString(&rs.host[0])
	port := strconv.Itoa(int(rs.port))
	var a C.dp_addr_t
	addr := strings.TrimSuffix(host, ".")
	if C.dp_address(&a, ifindex, &rs.host[0], step(end)) == 0 && a.addr[0] != 0 {
		addr = C.GoString(&a.addr[0])
	}
	return Found{
		Instance:    sanitizeName(C.GoString(&name[0])),
		WorkerID:    txt[txtWorkerID],
		Fingerprint: txt[txtFingerprint],
		URLs:        []string{"https://" + net.JoinHostPort(addr, port)},
	}, nil
}

// Discover returns the URLs of the workers advertising fingerprint, browsing for up to
// DiscoveryTimeout (less when ctx ends sooner).
func (r *Responder) Discover(ctx context.Context, fingerprint string) ([]string, error) {
	found, err := r.browse(ctx, discoverTimeout, true)
	if err != nil {
		return nil, err
	}
	return matching(found, fingerprint), nil
}

// LocalHostName is the Mac's Bonjour host name, without ".local".
func (r *Responder) LocalHostName() string {
	if n, ok := scName(1); ok {
		return n
	}
	h, _ := os.Hostname()
	return strings.TrimSuffix(h, ".local")
}

// ComputerName is the Mac's user-visible name (System Settings › General › Sharing).
func (r *Responder) ComputerName() string {
	if n, ok := scName(0); ok {
		return n
	}
	return r.LocalHostName()
}

// scName reads a name from SystemConfiguration.
func scName(which int) (string, bool) {
	var buf [256]C.char
	if C.dp_name(C.int(which), &buf[0], C.int(len(buf))) == 0 {
		return "", false
	}
	n := strings.TrimSpace(C.GoString(&buf[0]))
	return n, n != ""
}
