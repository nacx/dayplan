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

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	syncv1 "github.com/nacx/dayplan/api/gen/dayplan/sync/v1"
	"github.com/nacx/dayplan/api/gen/dayplan/sync/v1/syncv1connect"
	"github.com/nacx/dayplan/internal/core"
)

// Push limits, under the worker's (1000 records, 4 MiB by proto.Size) with a margin.
const (
	outboxPage     = 1000
	maxPushRecords = 1000
	maxPushBytes   = 3<<20 + 512<<10 // 3.5 MiB
	recordOverhead = 8               // a repeated field's tag and length prefix, at most
)

// chunk splits writes, in order, into pushes of at most maxRecords records and maxBytes bytes
// (by proto.Size). A record larger than maxBytes on its own goes alone.
func chunk(ws []core.GroupWrite, maxRecords, maxBytes int) [][]core.GroupWrite {
	var (
		out  [][]core.GroupWrite
		cur  []core.GroupWrite
		size int
	)
	for _, w := range ws {
		n := proto.Size(seal(w)) + recordOverhead
		if len(cur) > 0 && (len(cur) == maxRecords || size+n > maxBytes) {
			out = append(out, cur)
			cur, size = nil, 0
		}
		cur = append(cur, w)
		size += n
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// pushed is the outcome of a push: the worker's head seq after the last push (0 when nothing
// was pushed) and the writes the worker refused as invalid.
type pushed struct {
	head    uint64
	refused []core.GroupWrite
}

// push sends the outbox to the worker in chunks and acks each chunk once the worker stored it,
// until the outbox is drained (writes made meanwhile included). It stops at the first failure;
// what was acked stays acked. A chunk the worker refuses as invalid is bisected down to the
// refused writes, which are dropped with the rest acked (settled at build: the outbox acks by
// seq only) and reported; their registers sync again on their next local write or a re-pair.
func (c *Client) push(ctx context.Context, s *session) (pushed, error) {
	var out pushed
	for {
		ws, err := c.store.Outbox(ctx, outboxPage)
		if err != nil {
			return out, fmt.Errorf("read the outbox: %w", err)
		}
		for _, part := range chunk(ws, maxPushRecords, maxPushBytes) {
			if err := c.pushOrSplit(ctx, s, part, &out); err != nil {
				return out, err
			}
		}
		if len(ws) < outboxPage {
			return out, nil
		}
	}
}

// pushOrSplit pushes ws and acks it; when the worker refuses it as invalid, it pushes each half
// in turn, down to the single refused writes, which it acks and adds to out.refused.
func (c *Client) pushOrSplit(ctx context.Context, s *session, ws []core.GroupWrite, out *pushed) error {
	head, err := c.pushChunk(ctx, s, ws)
	if err == nil {
		out.head = head
		return nil
	}
	if classify(err) != classRejected {
		return err
	}
	if len(ws) == 1 {
		if err := c.store.AckOutbox(ctx, ws[0].Seq); err != nil {
			return fmt.Errorf("ack the outbox: %w", err)
		}
		out.refused = append(out.refused, ws[0])
		c.cfg.logger.Error("sync: the worker refused a record; it was dropped", "entity", ws[0].Entity,
			"id", ws[0].ID, "group", ws[0].Group, "error", describe(err))
		return nil
	}
	half := len(ws) / 2
	if err := c.pushOrSplit(ctx, s, ws[:half], out); err != nil {
		return err
	}
	return c.pushOrSplit(ctx, s, ws[half:], out)
}

// pushChunk pushes one chunk, acks it and returns the worker's head seq.
func (c *Client) pushChunk(ctx context.Context, s *session, ws []core.GroupWrite) (uint64, error) {
	req := &syncv1.PushRequest{Records: make([]*syncv1.Record, len(ws))}
	var upTo uint64
	for i, w := range ws {
		req.Records[i] = seal(w)
		upTo = max(upTo, w.Seq)
	}
	var head uint64
	err := s.call(ctx, callTimeout, func(ctx context.Context, sc syncv1connect.SyncServiceClient) error {
		res, err := sc.Push(ctx, connect.NewRequest(req))
		if err != nil {
			return err
		}
		head = res.Msg.GetHeadSeq()
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := c.store.AckOutbox(ctx, upTo); err != nil {
		return 0, fmt.Errorf("ack the outbox: %w", err)
	}
	c.cfg.logger.Debug("sync pushed", "records", len(ws))
	return head, nil
}
