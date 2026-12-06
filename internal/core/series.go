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

package core

import (
	"context"
	"errors"
	"fmt"
)

// errNotImplemented is returned (wrapped) by the recurrence commands until they are built.
var errNotImplemented = errors.New("not implemented")

// SetRecurrence implements Planner.
func (s *Service) SetRecurrence(_ context.Context, _ SetRecurrence) (Result, error) {
	return Result{}, fmt.Errorf("set recurrence: %w", errNotImplemented)
}

// StopRecurrence implements Planner.
func (s *Service) StopRecurrence(_ context.Context, _ StopRecurrence) (Result, error) {
	return Result{}, fmt.Errorf("stop recurrence: %w", errNotImplemented)
}
