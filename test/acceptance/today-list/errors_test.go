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

package todaylist_test

import (
	"context"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	dayplanv1 "github.com/nacx/dayplan/api/gen/dayplan/v1"
	"github.com/nacx/dayplan/test/acceptance/harness"
)

// AC-11: unknown ids give not-found, invalid input gives invalid-argument, and nothing changes.
func TestAC11_ErrorsChangeNothing(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	live := harness.Add(t, c, clientA, "Live", nil)
	harness.SetNotes(t, c, clientA, live.GetId(), "notes")
	deleted := harness.Add(t, c, clientA, "Deleted", nil)
	harness.Remove(t, c, clientA, deleted.GetId())
	unknown := uuid.NewString()
	tooLong := strings.Repeat("a", 1001)
	tooLongNotes := strings.Repeat("n", 100_001)

	update := func(client, id, title, notes string, paths ...string) error {
		_, err := c.UpdateTask(ctx, updateReq(client, id, title, notes, paths...))
		return err
	}
	completeErr := func(client, id string) error {
		_, err := c.CompleteTask(ctx, connect.NewRequest(&dayplanv1.CompleteTaskRequest{ClientId: client, TaskId: id}))
		return err
	}
	uncompleteErr := func(client, id string) error {
		_, err := c.UncompleteTask(ctx, connect.NewRequest(&dayplanv1.UncompleteTaskRequest{ClientId: client, TaskId: id}))
		return err
	}
	deleteErr := func(client, id string) error {
		_, err := c.DeleteTask(ctx, connect.NewRequest(&dayplanv1.DeleteTaskRequest{ClientId: client, TaskId: id}))
		return err
	}
	addErr := func(client, title string) error {
		_, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: title}))
		return err
	}
	addWithIDErr := func(client, id string) error {
		_, err := c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: client, Title: "x", TaskId: id}))
		return err
	}

	tests := []struct {
		name string
		call func() error
		want connect.Code
	}{
		// Unknown or already-deleted ids.
		{"update title of unknown id", func() error { return update(clientA, unknown, "x", "", "title") }, connect.CodeNotFound},
		{"update notes of unknown id", func() error { return update(clientA, unknown, "", "x", "notes") }, connect.CodeNotFound},
		{"complete unknown id", func() error { return completeErr(clientA, unknown) }, connect.CodeNotFound},
		{"uncomplete unknown id", func() error { return uncompleteErr(clientA, unknown) }, connect.CodeNotFound},
		{"delete unknown id", func() error { return deleteErr(clientA, unknown) }, connect.CodeNotFound},
		{"update deleted task", func() error { return update(clientB, deleted.GetId(), "x", "", "title") }, connect.CodeNotFound},
		{"complete deleted task", func() error { return completeErr(clientB, deleted.GetId()) }, connect.CodeNotFound},
		{"uncomplete deleted task", func() error { return uncompleteErr(clientB, deleted.GetId()) }, connect.CodeNotFound},
		{"delete deleted task", func() error { return deleteErr(clientB, deleted.GetId()) }, connect.CodeNotFound},

		// Invalid titles and notes.
		{"add empty title", func() error { return addErr(clientA, "") }, connect.CodeInvalidArgument},
		{"add blank title", func() error { return addErr(clientA, "   ") }, connect.CodeInvalidArgument},
		{"add over-long title", func() error { return addErr(clientA, tooLong) }, connect.CodeInvalidArgument},
		{"update empty title", func() error { return update(clientA, live.GetId(), "", "", "title") }, connect.CodeInvalidArgument},
		{"update blank title", func() error { return update(clientA, live.GetId(), "  ", "", "title") }, connect.CodeInvalidArgument},
		{"update over-long title", func() error { return update(clientA, live.GetId(), tooLong, "", "title") }, connect.CodeInvalidArgument},
		{"update over-long notes", func() error { return update(clientA, live.GetId(), "", tooLongNotes, "notes") }, connect.CodeInvalidArgument},
		{"update without mask", func() error {
			_, err := c.UpdateTask(ctx, connect.NewRequest(&dayplanv1.UpdateTaskRequest{
				ClientId: clientA, Task: &dayplanv1.Task{Id: live.GetId(), Title: "x"},
			}))
			return err
		}, connect.CodeInvalidArgument},
		{"update without task", func() error {
			_, err := c.UpdateTask(ctx, connect.NewRequest(&dayplanv1.UpdateTaskRequest{
				ClientId: clientA, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
			}))
			return err
		}, connect.CodeInvalidArgument},

		// Client-chosen ids on add: an id ever used, even by a deleted task, already exists.
		{"add with live task id", func() error { return addWithIDErr(clientA, live.GetId()) }, connect.CodeAlreadyExists},
		{"add with deleted task id", func() error { return addWithIDErr(clientB, deleted.GetId()) }, connect.CodeAlreadyExists},

		// Malformed ids.
		{"add malformed id", func() error { return addWithIDErr(clientA, "not-a-uuid") }, connect.CodeInvalidArgument},
		{"complete malformed id", func() error { return completeErr(clientA, "not-a-uuid") }, connect.CodeInvalidArgument},
		{"update malformed id", func() error { return update(clientA, "not-a-uuid", "x", "", "title") }, connect.CodeInvalidArgument},

		// Missing or over-long client_id on every mutation.
		{"add without client_id", func() error { return addErr("", "x") }, connect.CodeInvalidArgument},
		{"add with over-long client_id", func() error { return addErr(strings.Repeat("c", 65), "x") }, connect.CodeInvalidArgument},
		{"update without client_id", func() error { return update("", live.GetId(), "x", "", "title") }, connect.CodeInvalidArgument},
		{"complete without client_id", func() error { return completeErr("", live.GetId()) }, connect.CodeInvalidArgument},
		{"uncomplete without client_id", func() error { return uncompleteErr("", live.GetId()) }, connect.CodeInvalidArgument},
		{"delete without client_id", func() error { return deleteErr("", live.GetId()) }, connect.CodeInvalidArgument},
		{"undo without client_id", func() error {
			_, err := c.Undo(ctx, connect.NewRequest(&dayplanv1.UndoRequest{}))
			return err
		}, connect.CodeInvalidArgument},
		{"redo without client_id", func() error {
			_, err := c.Redo(ctx, connect.NewRequest(&dayplanv1.RedoRequest{}))
			return err
		}, connect.CodeInvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := harness.TodayList(t, c)
			err := tt.call()
			if got := connect.CodeOf(err); err == nil || got != tt.want {
				t.Errorf("code = %v (%v), want %v", got, err, tt.want)
			}
			if after := harness.TodayList(t, c); !after.Equal(before) {
				t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}

// AC-11: text limits count characters, not bytes: a title of exactly 1000 multibyte characters is
// accepted on add and update, and one more character is invalid-argument.
func TestAC11_LimitsCountCharacters(t *testing.T) {
	ctx := context.Background()
	c := harness.NewClient(t)
	atLimit := strings.Repeat("日", 1000)

	task := harness.Add(t, c, clientA, atLimit, nil)
	if task.GetTitle() != atLimit {
		t.Errorf("added title has %d characters, want 1000", len([]rune(task.GetTitle())))
	}
	res, err := c.UpdateTask(ctx, updateReq(clientA, task.GetId(), atLimit, strings.Repeat("ノ", 2000), "title", "notes"))
	if err != nil {
		t.Fatalf("UpdateTask with a 1000-character multibyte title: %v", err)
	}
	if res.Msg.GetTask().GetTitle() != atLimit {
		t.Errorf("updated title has %d characters, want 1000", len([]rune(res.Msg.GetTask().GetTitle())))
	}

	before := harness.TodayList(t, c)
	_, err = c.AddTask(ctx, connect.NewRequest(&dayplanv1.AddTaskRequest{ClientId: clientA, Title: atLimit + "日"}))
	if got := connect.CodeOf(err); err == nil || got != connect.CodeInvalidArgument {
		t.Errorf("add 1001-character title: code = %v (%v), want %v", got, err, connect.CodeInvalidArgument)
	}
	if after := harness.TodayList(t, c); !after.Equal(before) {
		t.Errorf("the failed call changed the snapshot:\nbefore %v\nafter  %v", before, after)
	}
}
