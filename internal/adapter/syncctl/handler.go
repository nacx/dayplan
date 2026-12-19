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

package syncctl

import (
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"

	"github.com/nacx/dayplan/api/gen/dayplan/v1/dayplanv1connect"
)

// server serves SyncControlService over a Controller.
type server struct {
	dayplanv1connect.UnimplementedSyncControlServiceHandler
	c *Controller
}

var _ dayplanv1connect.SyncControlServiceHandler = (*server)(nil)

// NewHandler returns the path prefix and HTTP handler serving SyncControlService over c,
// validating requests against the proto constraints. main mounts it beside the planner API on
// the webview's asset server only, never on the network.
func NewHandler(c *Controller) (string, http.Handler) {
	return dayplanv1connect.NewSyncControlServiceHandler(&server{c: c},
		connect.WithInterceptors(validate.NewInterceptor()))
}
