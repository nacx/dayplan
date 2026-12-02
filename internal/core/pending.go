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
)

// PendingCount implements Planner.
func (s *Service) PendingCount(context.Context) (int, error) {
	return 0, errors.New("not implemented")
}

// WatchPendingCount implements Planner.
func (s *Service) WatchPendingCount(ctx context.Context) <-chan int {
	ch := make(chan int, 1)
	go func() {
		<-ctx.Done()
		close(ch)
	}()
	return ch
}
