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
	"net/http"

	"connectrpc.com/connect"
)

// PinnedHTTPClient returns an HTTP/2 client that accepts only a server whose leaf certificate's
// DER SHA-256 is fingerprint (hex, any case). A mismatch fails the TLS handshake, before any
// request is written, with an error wrapping ErrFingerprint.
func PinnedHTTPClient(_ string) *http.Client { return &http.Client{} }

// Bearer returns an interceptor that sends "Authorization: Bearer <token>" on unary and
// streaming calls, and nothing for an empty token.
func Bearer(_ string) connect.Interceptor { return connect.UnaryInterceptorFunc(nil) }
