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

package bridge

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"
)

// nsdAdapter is the sync client's Discoverer over the Kotlin NsdDiscoverer. The session already
// bounds each Discover (syncclient.DiscoveryTimeout) and caps and trims what it returns; the
// adapter turns that bound into the Kotlin call's timeout, returns as soon as ctx ends (a late
// Kotlin answer is dropped), and builds https URLs from the "host:port" lines, dropping junk.
type nsdAdapter struct {
	k NsdDiscoverer
}

// noDeadline bounds a Discover whose ctx has no deadline (the session always sets one).
const noDeadline = 3 * time.Second

// Discover implements syncclient.Discoverer.
func (a nsdAdapter) Discover(ctx context.Context, fingerprint string) ([]string, error) {
	timeout := noDeadline
	if d, ok := ctx.Deadline(); ok {
		timeout = time.Until(d)
	}
	if timeout <= 0 {
		return nil, context.DeadlineExceeded
	}
	type answer struct {
		lines string
		err   error
	}
	out := make(chan answer, 1) // buffered: a late answer never blocks the Kotlin thread
	go func() {
		lines, err := a.k.Discover(fingerprint, timeout.Milliseconds())
		out <- answer{lines, err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case ans := <-out:
		if ans.err != nil {
			return nil, ans.err
		}
		return nsdURLs(ans.lines), nil
	}
}

// nsdURLs turns "host:port" lines into https URLs, skipping blank or malformed lines.
func nsdURLs(lines string) []string {
	var urls []string
	for _, line := range strings.Split(lines, "\n") {
		host, port, err := net.SplitHostPort(strings.TrimSpace(line))
		if err != nil || host == "" || strings.ContainsAny(host, "/@?#% ") {
			continue
		}
		if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
			continue
		}
		urls = append(urls, "https://"+net.JoinHostPort(host, port))
	}
	return urls
}
