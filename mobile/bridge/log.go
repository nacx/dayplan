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
	"bytes"
	"context"
	"log/slog"
	"strings"
)

// newLogger returns a logger writing to sink at Info and above, or discarding when sink is nil.
// gomobile would otherwise send stderr to logcat as "GoLog", every line at ERROR (ADR 0038).
func newLogger(sink LogSink) *slog.Logger {
	if sink == nil {
		return slog.New(slog.DiscardHandler)
	}
	return slog.New(&sinkHandler{sink: sink, level: slog.LevelInfo})
}

// sinkHandler formats each record as one logfmt line (slog's text format, without the time and the
// level, which logcat shows itself) and hands it to the sink with its level.
type sinkHandler struct {
	sink  LogSink
	level slog.Leveler
	// ops replay WithAttrs and WithGroup, in order, on each record's text handler.
	ops []func(slog.Handler) slog.Handler
}

func (h *sinkHandler) Enabled(_ context.Context, l slog.Level) bool { return l >= h.level.Level() }

func (h *sinkHandler) Handle(ctx context.Context, r slog.Record) error {
	var buf bytes.Buffer
	var t slog.Handler = slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && (a.Key == slog.TimeKey || a.Key == slog.LevelKey) {
				return slog.Attr{}
			}
			return a
		},
	})
	for _, op := range h.ops {
		t = op(t)
	}
	if err := t.Handle(ctx, r); err != nil {
		return err
	}
	h.sink.Log(int(r.Level), strings.TrimRight(buf.String(), "\n"))
	return nil
}

func (h *sinkHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.with(func(t slog.Handler) slog.Handler { return t.WithAttrs(attrs) })
}

func (h *sinkHandler) WithGroup(name string) slog.Handler {
	return h.with(func(t slog.Handler) slog.Handler { return t.WithGroup(name) })
}

func (h *sinkHandler) with(op func(slog.Handler) slog.Handler) *sinkHandler {
	ops := append(append([]func(slog.Handler) slog.Handler(nil), h.ops...), op)
	return &sinkHandler{sink: h.sink, level: h.level, ops: ops}
}
