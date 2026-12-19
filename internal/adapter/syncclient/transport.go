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

package syncclient

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"connectrpc.com/connect"
)

// Transport timeouts. Watch is a stream: only its response headers are bounded, and its
// liveness comes from HTTP/2 pings and the client's watchdog.
const (
	dialTimeout    = 10 * time.Second
	tlsTimeout     = 10 * time.Second
	headerTimeout  = 30 * time.Second
	pingIdle       = 30 * time.Second
	pingTimeout    = 15 * time.Second
	idleConnExpiry = 90 * time.Second
)

// PinnedHTTPClient returns an HTTP/2 client that accepts only a server whose leaf certificate's
// DER SHA-256 is fingerprint (hex, any case), whatever its name or issuer: devices pin the
// worker's certificate instead of trusting a CA (docs/adr/0030-sync-transport-and-pairing.md).
// A mismatch fails the TLS handshake, before any request is written, with an error wrapping
// ErrFingerprint. Idle connections are pinged, so a connection that died during sleep fails
// within about 45 s.
func PinnedHTTPClient(fingerprint string) *http.Client {
	want := strings.ToLower(fingerprint)
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// The CA and host name checks are replaced by the pin in VerifyConnection.
		InsecureSkipVerify: true, //nolint:gosec // verified by the pinned fingerprint below
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return fmt.Errorf("%w: no certificate", ErrFingerprint)
			}
			sum := sha256.Sum256(cs.PeerCertificates[0].Raw)
			if hex.EncodeToString(sum[:]) != want {
				return ErrFingerprint
			}
			return nil
		},
	}
	return &http.Client{Transport: httpsOnly{&http.Transport{
		DialContext:           (&net.Dialer{Timeout: dialTimeout}).DialContext,
		TLSClientConfig:       cfg,
		TLSHandshakeTimeout:   tlsTimeout,
		ResponseHeaderTimeout: headerTimeout,
		IdleConnTimeout:       idleConnExpiry,
		ForceAttemptHTTP2:     true,
		HTTP2:                 &http.HTTP2Config{SendPingTimeout: pingIdle, PingTimeout: pingTimeout},
	}}}
}

// errNotHTTPS refuses a request the pin couldn't protect.
var errNotHTTPS = errors.New("syncclient: refusing a non-https request: the certificate pin needs TLS")

// httpsOnly refuses, before dialing, every request (redirects included) whose scheme isn't
// https: http.Transport ignores TLSClientConfig, and so the pin, for http URLs.
type httpsOnly struct{ rt http.RoundTripper }

// Unwrap returns the pinned transport, for tests that tune it (HTTP/1.1 only, say).
func (h httpsOnly) Unwrap() http.RoundTripper { return h.rt }

func (h httpsOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != "https" {
		if req.Body != nil {
			_ = req.Body.Close()
		}
		return nil, errNotHTTPS
	}
	return h.rt.RoundTrip(req)
}

// Bearer returns an interceptor that sends "Authorization: Bearer <token>" on unary and
// streaming calls, and no header for an empty token.
func Bearer(token string) connect.Interceptor { return bearer(token) }

type bearer string

func (b bearer) set(h http.Header) {
	if b != "" {
		h.Set("Authorization", "Bearer "+string(b))
	}
}

func (b bearer) WrapUnary(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		b.set(req.Header())
		return next(ctx, req)
	}
}

func (b bearer) WrapStreamingClient(next connect.StreamingClientFunc) connect.StreamingClientFunc {
	return func(ctx context.Context, spec connect.Spec) connect.StreamingClientConn {
		conn := next(ctx, spec)
		b.set(conn.RequestHeader())
		return conn
	}
}

func (b bearer) WrapStreamingHandler(next connect.StreamingHandlerFunc) connect.StreamingHandlerFunc {
	return next
}
