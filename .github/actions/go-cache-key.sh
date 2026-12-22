#!/usr/bin/env bash
# Copyright 2026 Ignasi Barrera
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Prints, as GitHub step outputs, the paths, key and restore keys of a job's Go cache: the build
# cache, the module cache and golangci-lint's cache. Used by the setup and save-go-cache actions,
# which must agree on all three (the paths are part of a cache's identity).
#
# The key ends with the commit, so every push to a main branch saves a fresh cache; a run restores
# the newest one of the same job, Go version and modules, or failing that of the same job.
#
# Usage: go-cache-key.sh <job cache name> >> "$GITHUB_OUTPUT"
set -euo pipefail

name="$1"
gocache="$(go env GOCACHE)"
lintcache="$(dirname "$gocache")/golangci-lint" # os.UserCacheDir, as golangci-lint uses
mkdir -p "$lintcache" # a cache path must exist to be saved
sums="$(cat go.sum api/go.sum tools/go.sum tools/protoc/go.sum | shasum -a 256 | cut -c1-16)"
prefix="go-${RUNNER_OS}-${RUNNER_ARCH}-$(go env GOVERSION)-${name}"

echo "paths<<EOF"
echo "$gocache"
go env GOMODCACHE
echo "$lintcache"
echo "EOF"
echo "key=${prefix}-${sums}-${GITHUB_SHA}"
echo "restore-keys<<EOF"
echo "${prefix}-${sums}-"
echo "${prefix}-"
echo "EOF"
