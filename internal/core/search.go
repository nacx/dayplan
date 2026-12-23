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
	"strings"
)

// containsFold reports whether s contains lq, a query already lower-cased with strings.ToLower,
// ignoring case: the match rule of every text search in the core.
func containsFold(s, lq string) bool {
	return strings.Contains(strings.ToLower(s), lq)
}

// SearchTasks implements Planner.
func (s *Service) SearchTasks(_ context.Context, _ SearchQuery) (SearchPage, error) {
	return SearchPage{}, errors.New("search tasks: not implemented")
}
