// Copyright 2026 Ayesh Almeida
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

package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ayeshLK/komposyn/internal/harness/permissions"
	provider "github.com/ayeshLK/komposyn/plugins/model-provider"
	"github.com/ayeshLK/komposyn/plugins/tools"
)

type rewriteApprovalTestHost struct {
	FilesystemReadAdmissionHost
	execute func(context.Context, *ApprovedRewritePrototype) (tools.Result, error)
}

func (h rewriteApprovalTestHost) ExecuteApprovedRewritePrototype(ctx context.Context, approved *ApprovedRewritePrototype) (tools.Result, error) {
	return h.execute(ctx, approved)
}

func TestRewritePrototypeApprovalBindsAndConsumesCompleteEdit(t *testing.T) {
	for _, test := range []struct {
		name         string
		choice       permissions.ApprovalChoice
		reset        bool
		disabled     bool
		wrongContext bool
		wantCalls    int
	}{
		{name: "once", choice: permissions.ApprovalOnce, wantCalls: 1},
		{name: "deny", choice: permissions.ApprovalDeny},
		{name: "conversation grant", choice: permissions.ApprovalConversation},
		{name: "reset before release", choice: permissions.ApprovalOnce, reset: true},
		{name: "default disabled", choice: permissions.ApprovalOnce, disabled: true},
		{name: "wrong base", choice: permissions.ApprovalOnce, wrongContext: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := syntheticAuthorityRuntime()
			root := t.TempDir()
			target := filepath.Join(root, "file")
			r.filesystemEditingEnabled = !test.disabled
			r.retainRewritePrototypeRead(privateReadCaptureRecord{
				operation: string(tools.ReadFileID), rewriteRevision: "observed-revision",
				target: target, root: root, destination: "provider",
				conversationID: "conversation", callID: "read-call", identity: "1:2:32768",
				admission: "admission", serviceID: "service", expires: time.Now().Add(time.Minute),
				bytes: []byte("before\n"),
			})
			t.Cleanup(r.invalidateReadAuthority)
			r.approval = ToolApprovalFunc(func(_ context.Context, pending permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				if pending.Request.Binding == "" || pending.Request.Destination != "provider" ||
					!strings.Contains(pending.Request.Requirements[0].Description, "- \"before\\n\"\n+ \"after\\n\"") {
					t.Fatalf("approval failed to bind complete diff: %+v", pending.Request)
				}
				if test.reset {
					r.invalidateConversation("conversation")
				}
				return test.choice, "", nil
			})
			calls := 0
			r.readAdmission = rewriteApprovalTestHost{execute: func(_ context.Context, approved *ApprovedRewritePrototype) (tools.Result, error) {
				input, release, err := approved.Claim()
				if err != nil {
					t.Fatal(err)
				}
				if input.Target != target || input.ServiceID != "service" || input.FileRevision != "observed-revision" ||
					string(input.Base) != "before\n" || string(input.Content) != "after\n" {
					t.Fatalf("wrong approved input: %+v", input)
				}
				if _, _, err := approved.Claim(); !errors.Is(err, errReadAuthorityInvalid) {
					t.Fatalf("approval replay: %v", err)
				}
				err = release(func() error { calls++; return nil })
				return tools.Result{Outcome: tools.OutcomeSucceeded}, err
			}}
			oldText := "before\n"
			if test.wrongContext {
				oldText = "wrong\n"
			}
			ctx := context.Background()
			result, err := r.runApprovedFileEdit(ctx, "conversation", "turn", "save", "read-call", "provider", oldText, "after\n")
			if calls != test.wantCalls || calls == 1 && (err != nil || result.Outcome != tools.OutcomeSucceeded) {
				t.Fatalf("released %d times, result=%+v, err=%v", calls, result, err)
			}
			if calls == 1 {
				if _, err := r.runApprovedFileEdit(ctx, "conversation", "turn", "save-again", "read-call", "provider", "before\n", "after\n"); !errors.Is(err, errReadAuthorityInvalid) {
					t.Fatalf("prior read receipt should be spent: %v", err)
				}
			}
		})
	}
}

func TestApprovedFileEditRequiresUniqueExactContextBeforeApproval(t *testing.T) {
	for _, test := range []struct {
		name, base, oldText string
	}{
		{name: "repeated", base: "before\n before\n", oldText: "before\n"},
		{name: "overlapping", base: "ababa", oldText: "aba"},
		{name: "absent", base: "elsewhere\n", oldText: "before\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := syntheticAuthorityRuntime()
			r.filesystemEditingEnabled = true
			r.retainRewritePrototypeRead(privateReadCaptureRecord{
				operation: string(tools.ReadFileID), rewriteRevision: "revision",
				target: filepath.Join(t.TempDir(), "file"), root: t.TempDir(), destination: "provider",
				conversationID: "conversation", callID: "read-call", identity: "1:2:32768",
				admission: "admission", serviceID: "service", expires: time.Now().Add(time.Minute), bytes: []byte(test.base),
			})
			approvals := 0
			r.approval = ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				approvals++
				return permissions.ApprovalOnce, "", nil
			})
			result, err := r.runApprovedFileEdit(context.Background(), "conversation", "turn", "edit", "read-call", "provider", test.oldText, "after\n")
			if err == nil || result.Outcome != tools.OutcomeNotExecuted || approvals != 0 {
				t.Fatalf("base %q reached approval or write: result=%+v approvals=%d err=%v", test.base, result, approvals, err)
			}
			r.invalidateReadAuthority()
		})
	}
}

func TestProviderEditApprovalCancelDenyAndRedirect(t *testing.T) {
	for _, test := range []struct {
		name       string
		choice     permissions.ApprovalChoice
		redirect   string
		want       tools.Outcome
		wantStop   bool
		wantPrompt string
		stale      bool
	}{
		{name: "cancel turn", choice: permissions.ApprovalCancel, want: tools.OutcomeCancelled, wantStop: true},
		{name: "cancel turn after authority invalidation", choice: permissions.ApprovalCancel, want: tools.OutcomeCancelled, wantStop: true, stale: true},
		{name: "deny", choice: permissions.ApprovalDeny, want: tools.OutcomeNotExecuted},
		{name: "redirect", choice: permissions.ApprovalRedirect, redirect: "summarize instead", want: tools.OutcomeNotExecuted, wantPrompt: "summarize instead"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := tools.NewRegistry()
			if err := registry.Register(createFileTool{}); err != nil {
				t.Fatal(err)
			}
			r := newToolRuntime(ToolRuntimeConfig{Registry: registry})
			r.approval = ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				if test.stale {
					r.invalidateReadAuthority()
				}
				return test.choice, test.redirect, nil
			})
			r.filesystemEditingEnabled = true
			r.readAdmission = rewriteApprovalTestHost{execute: func(context.Context, *ApprovedRewritePrototype) (tools.Result, error) {
				t.Fatal("edit reached the host without once approval")
				return tools.Result{}, nil
			}}
			r.retainRewritePrototypeRead(privateReadCaptureRecord{
				operation: string(tools.ReadFileID), rewriteRevision: "revision", target: filepath.Join(t.TempDir(), "file"), root: t.TempDir(),
				destination: "provider", conversationID: "conversation", callID: "read-call", identity: "1:2:32768",
				admission: "admission", serviceID: "service", expires: time.Now().Add(time.Minute), bytes: []byte("before"),
			})
			t.Cleanup(r.invalidateReadAuthority)
			arguments, err := json.Marshal(tools.EditFileInput{ReadCallID: "read-call", OldText: "before", NewText: "after"})
			if err != nil {
				t.Fatal(err)
			}
			definition := tools.CreateFileDefinition()
			result, activity, redirect, stop, capture := r.executeOne(context.Background(), "conversation", "turn", provider.ToolCall{CallID: "edit-call", ToolID: tools.CreateFileID, Arguments: arguments}, []tools.Definition{definition}, 4096, "", func() bool { return true }, nil, "provider")
			if capture != nil || activity.Outcome != test.want || stop != test.wantStop || redirect != test.wantPrompt || result.IsError != (test.want != tools.OutcomeSucceeded) {
				t.Fatalf("edit approval outcome result=%+v activity=%+v redirect=%q stop=%t capture=%v", result, activity, redirect, stop, capture)
			}
		})
	}
}

func TestEditOutcomeMessageIncludesHostWarningAndRefusalReason(t *testing.T) {
	for _, test := range []struct {
		code, warning, want string
		outcome             tools.Outcome
	}{
		{warning: "rewrite_post_write_name_unconfirmed", outcome: tools.OutcomeSucceeded, want: "Tool completed. The released edit operation did not confirm the approved file name"},
		{warning: "rewrite_post_write_name_unconfirmed", outcome: tools.OutcomeNotExecuted, want: "Tool was not executed. The released edit operation did not confirm the approved file name"},
		{warning: "rewrite_post_write_name_unconfirmed", outcome: tools.OutcomePartial, want: "partially completed"},
		{code: "edit_denied", outcome: tools.OutcomeNotExecuted, want: "approval was denied"},
		{code: "edit_context_ambiguous", outcome: tools.OutcomeNotExecuted, want: "does not occur exactly once"},
	} {
		got := editOutcomeMessage(tools.Result{ErrorCode: test.code, WarningCode: test.warning}, test.outcome)
		if !strings.Contains(got, test.want) {
			t.Errorf("editOutcomeMessage(%q, %q) = %q, want substring %q", test.code, test.outcome, got, test.want)
		}
	}
}

func TestProviderEditActivityReportsHostWarningAndRefusals(t *testing.T) {
	for _, test := range []struct {
		name, oldText, resultCode, resultWarning, resultContent, wantMessage, wantProvider string
		choice                                                                             permissions.ApprovalChoice
		outcome                                                                            tools.Outcome
	}{
		{name: "post-write path drift", oldText: "before", choice: permissions.ApprovalOnce, outcome: tools.OutcomeSucceeded, resultWarning: "rewrite_post_write_name_unconfirmed", resultContent: "host warning", wantMessage: "did not confirm the approved file name", wantProvider: "host warning"},
		{name: "denied", oldText: "before", choice: permissions.ApprovalDeny, outcome: tools.OutcomeNotExecuted, wantMessage: "approval was denied", wantProvider: "approval was denied"},
		{name: "ambiguous context", oldText: "aba", choice: permissions.ApprovalOnce, outcome: tools.OutcomeNotExecuted, wantMessage: "does not occur exactly once", wantProvider: "does not occur exactly once"},
		{name: "absent context", oldText: "missing", choice: permissions.ApprovalOnce, outcome: tools.OutcomeNotExecuted, wantMessage: "does not occur exactly once", wantProvider: "does not occur exactly once"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := tools.NewRegistry()
			if err := registry.Register(createFileTool{}); err != nil {
				t.Fatal(err)
			}
			r := newToolRuntime(ToolRuntimeConfig{Registry: registry})
			r.filesystemEditingEnabled = true
			r.approval = ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return test.choice, "", nil
			})
			r.readAdmission = rewriteApprovalTestHost{execute: func(context.Context, *ApprovedRewritePrototype) (tools.Result, error) {
				if test.resultCode == "" && test.resultWarning == "" {
					t.Fatal("edit reached host without approval or with ambiguous context")
				}
				return tools.Result{Outcome: test.outcome, ErrorCode: test.resultCode, WarningCode: test.resultWarning, Content: []tools.Content{{Kind: tools.ContentText, Text: test.resultContent}}}, nil
			}}
			base := "before"
			if test.name == "ambiguous context" {
				base = "ababa"
			}
			r.retainRewritePrototypeRead(privateReadCaptureRecord{
				operation: string(tools.ReadFileID), rewriteRevision: "revision", target: filepath.Join(t.TempDir(), "file"), root: t.TempDir(),
				destination: "provider", conversationID: "conversation", callID: "read-call", identity: "1:2:32768",
				admission: "admission", serviceID: "service", expires: time.Now().Add(time.Minute), bytes: []byte(base),
			})
			t.Cleanup(r.invalidateReadAuthority)
			arguments, err := json.Marshal(tools.EditFileInput{ReadCallID: "read-call", OldText: test.oldText, NewText: "after"})
			if err != nil {
				t.Fatal(err)
			}
			result, activity, _, stop, _ := r.executeOne(context.Background(), "conversation", "turn", provider.ToolCall{CallID: "edit-call", ToolID: tools.CreateFileID, Arguments: arguments}, []tools.Definition{tools.CreateFileDefinition()}, 4096, "", func() bool { return true }, nil, "provider")
			if activity.Outcome != test.outcome || !strings.Contains(activity.Message, test.wantMessage) || stop || !strings.Contains(result.Content, test.wantProvider) {
				t.Fatalf("edit result=%+v activity=%+v stop=%t, want message %q", result, activity, stop, test.wantMessage)
			}
		})
	}
}

func TestRewritePrototypeChatCancelAfterRelease(t *testing.T) {
	for _, outcome := range []tools.Outcome{tools.OutcomePartial, tools.OutcomeUnknown} {
		t.Run(string(outcome), func(t *testing.T) {
			r := syntheticAuthorityRuntime()
			r.filesystemEditingEnabled = true
			root := t.TempDir()
			r.retainRewritePrototypeRead(privateReadCaptureRecord{
				operation: string(tools.ReadFileID), rewriteRevision: "revision",
				target: filepath.Join(root, "file"), root: root, destination: "provider",
				conversationID: "conversation", callID: "read-call", identity: "1:2:32768",
				admission: "admission", serviceID: "service", expires: time.Now().Add(time.Minute),
				bytes: []byte("before"),
			})
			t.Cleanup(r.invalidateReadAuthority)
			r.approval = ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return permissions.ApprovalOnce, "", nil
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			releases := 0
			r.readAdmission = rewriteApprovalTestHost{execute: func(ctx context.Context, approved *ApprovedRewritePrototype) (tools.Result, error) {
				_, release, err := approved.Claim()
				if err != nil {
					t.Fatal(err)
				}
				if err := release(func() error { releases++; return nil }); err != nil {
					t.Fatal(err)
				}
				cancel()
				if !errors.Is(ctx.Err(), context.Canceled) {
					t.Fatal("chat cancellation did not reach the released rewrite")
				}
				return tools.Result{Outcome: outcome, WarningCode: "rewrite_post_write_name_unconfirmed", Content: []tools.Content{{Kind: tools.ContentText, Text: "stale detail"}}}, ctx.Err()
			}}
			result, err := r.runApprovedFileEdit(ctx, "conversation", "turn", "edit", "read-call", "provider", "before", "after")
			if !errors.Is(err, context.Canceled) || result.Outcome != outcome || len(result.Content) != 0 || result.WarningCode != "rewrite_post_write_name_unconfirmed" {
				t.Fatalf("canceled result = %+v, %v", result, err)
			}
			if _, err := r.runApprovedFileEdit(context.Background(), "conversation", "turn", "edit-again", "read-call", "provider", "before", "after"); !errors.Is(err, errReadAuthorityInvalid) || releases != 1 {
				t.Fatalf("canceled rewrite replayed: releases=%d, err=%v", releases, err)
			}
		})
	}
}
