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
	"fmt"
	"math"

	"connectrpc.com/connect"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// pull fetches the pages after prog.Cursor until the worker has nothing more, applies each to
// the replica and saves the cursor after it. A failure leaves the cursor after the last page
// applied: re-applying a page is harmless (ApplyRemote merges by stamp).
func (c *Client) pull(ctx context.Context, s *session, prog *core.SyncProgress) error {
	for {
		var res *syncv1.PullResponse
		err := s.call(ctx, callTimeout, func(ctx context.Context, sc syncv1connect.SyncServiceClient) error {
			r, err := sc.Pull(ctx, connect.NewRequest(&syncv1.PullRequest{AfterSeq: uint64(max(prog.Cursor, 0)), PageSize: c.cfg.pageSize}))
			if err != nil {
				return err
			}
			res = r.Msg
			return nil
		})
		if err != nil {
			return err
		}
		skipped, err := c.apply(ctx, res.GetRecords())
		if err != nil {
			return err
		}
		prog.Skipped += int64(skipped)
		next := res.GetNextSeq()
		if next > math.MaxInt64 {
			return fmt.Errorf("the worker returned cursor %d, past the largest seq", next)
		}
		prog.Cursor = max(prog.Cursor, int64(next))
		if err := c.store.SaveProgress(ctx, s.pairing.DeviceID, *prog); err != nil {
			return fmt.Errorf("save the sync cursor: %w", err)
		}
		c.cfg.logger.Debug("sync pulled", "records", len(res.GetRecords()), "skipped", skipped, "cursor", prog.Cursor)
		if !res.GetMore() || len(res.GetRecords()) == 0 {
			return nil
		}
	}
}

// apply opens and checks each record, skips (and logs) the ones the replica would refuse, and
// applies the rest grouped by the replica that wrote them, in the order each first appears. It
// returns how many it skipped.
func (c *Client) apply(ctx context.Context, rs []*syncv1.Record) (int, error) {
	var (
		order   []string
		batches = map[string][]core.GroupWrite{}
		skipped int
	)
	for _, r := range rs {
		w, err := open(r)
		if err == nil {
			err = core.CheckRemoteWrite(w)
		}
		if err != nil {
			skipped++
			c.cfg.logger.Warn("sync skipped a record", "entity", r.GetEntity(), "id", r.GetEntityId(),
				"group", r.GetGroup(), "replica", r.GetStamp().GetReplica(), "error", err)
			continue
		}
		if _, ok := batches[w.Stamp.Replica]; !ok {
			order = append(order, w.Stamp.Replica)
		}
		batches[w.Stamp.Replica] = append(batches[w.Stamp.Replica], w)
	}
	for _, replica := range order {
		if _, err := c.replica.ApplyRemote(ctx, core.RemoteBatch{Source: replica, Writes: batches[replica]}); err != nil {
			return 0, fmt.Errorf("apply %d writes of replica %s: %w", len(batches[replica]), replica, err)
		}
	}
	return skipped, nil
}
