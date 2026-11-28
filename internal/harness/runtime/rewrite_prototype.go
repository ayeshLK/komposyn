// Copyright 2026 Ayesh Almeida
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package runtime

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/ayeshLK/komposyn/internal/harness/permissions"
	"github.com/ayeshLK/komposyn/plugins/tools"
)

const rewritePrototypeTool tools.ID = "rewrite_file_prototype"

type rewritePrototypeHost interface {
	ExecuteApprovedRewritePrototype(context.Context, *ApprovedRewritePrototype) (tools.Result, error)
}

// RewritePrototypeInput is local host data, never an invocation schema.
type RewritePrototypeInput struct {
	Conversation, Root, Target, Identity, ServiceID, FileRevision string
	RootGeneration, PolicyRevision, CoverageRevision              uint64
	Base, Content                                                 []byte
}

// ApprovedRewritePrototype is issued only by the opt-in runtime after taking
// a complete approved read receipt and consuming one exact save approval.
type ApprovedRewritePrototype struct {
	input       RewritePrototypeInput
	claimed     atomic.Bool
	withCurrent func(func() error) error
}

func (a *ApprovedRewritePrototype) Claim() (RewritePrototypeInput, func(func() error) error, error) {
	if a == nil || a.withCurrent == nil || !a.claimed.CompareAndSwap(false, true) {
		return RewritePrototypeInput{}, nil, errReadAuthorityInvalid
	}
	if err := a.withCurrent(func() error { return nil }); err != nil {
		return RewritePrototypeInput{}, nil, err
	}
	return a.input, a.withCurrent, nil
}

func (r *toolRuntime) retainRewritePrototypeRead(capture privateReadCaptureRecord) {
	if !r.filesystemEditingEnabled || capture.operation != string(tools.ReadFileID) || capture.rewriteRevision == "" {
		return
	}
	r.clearRewritePrototypeRead()
	capture.bytes = bytes.Clone(capture.bytes)
	capture.timer = time.AfterFunc(time.Until(capture.expires), func() {
		r.readAuthorityMu.Lock()
		defer r.readAuthorityMu.Unlock()
		if r.rewritePrototypeRead.timer == capture.timer {
			r.clearRewritePrototypeRead()
		}
	})
	r.rewritePrototypeRead = capture
}

func (r *toolRuntime) clearRewritePrototypeRead() {
	if r.rewritePrototypeRead.timer != nil {
		r.rewritePrototypeRead.timer.Stop()
	}
	clear(r.rewritePrototypeRead.bytes)
	r.rewritePrototypeRead = privateReadCaptureRecord{}
}

// respondEditApproval records only the expected edit transaction. A once
// grant advances the read continuation through the runtime-owned transition;
// deny, cancel, and redirect preserve it only while the store revision stays
// current.
func (r *toolRuntime) respondEditApproval(id string, choice permissions.ApprovalChoice, redirect string, request permissions.Request, expectedEpoch uint64) (permissions.ApprovalResponse, error) {
	r.readAuthorityMu.Lock()
	beforeEpoch := r.readAuthorityEpoch
	if expectedEpoch != beforeEpoch {
		r.readAuthorityMu.Unlock()
		return permissions.ApprovalResponse{}, errReadAuthorityInvalid
	}
	response, err := r.coordinator.Respond(id, choice, redirect)
	if err == nil {
		if response.Outcome == permissions.ApprovalGranted {
			if !r.advanceReadAuthorityRevisionLocked(response.Transition, request, true) {
				err = errReadAuthorityInvalid
			}
		} else {
			currentRevision, _ := r.grants.Snapshot(request.ConversationID)
			if currentRevision != r.readGrantRevision {
				r.invalidateReadAuthorityLocked()
				err = errReadAuthorityInvalid
			}
		}
	}
	retired := beforeEpoch != r.readAuthorityEpoch
	r.readAuthorityMu.Unlock()
	if retired && r.retireHistory != nil {
		r.retireHistory(request.ConversationID)
	}
	if err != nil {
		return permissions.ApprovalResponse{}, err
	}
	return response, nil
}

// runApprovedFileEdit derives the base and target exclusively from the
// approved read receipt. The provider supplies one exact context and its
// replacement, never a pathname or revision claim.
func (r *toolRuntime) runApprovedFileEdit(ctx context.Context, conversation, turn, call, readCall, destination, oldText, newText string) (tools.Result, error) {
	r.readAuthorityMu.Lock()
	receipt := r.rewritePrototypeRead
	if receipt.conversationID != conversation || receipt.callID != readCall || receipt.destination != destination ||
		!time.Now().Before(receipt.expires) || receipt.rewriteRevision == "" {
		r.readAuthorityMu.Unlock()
		return tools.Result{Outcome: tools.OutcomeNotExecuted, ErrorCode: "edit_read_required"}, errReadAuthorityInvalid
	}
	base := string(receipt.bytes)
	r.readAuthorityMu.Unlock()
	index, unique := uniqueTextOffset(base, oldText)
	if !unique {
		return tools.Result{Outcome: tools.OutcomeNotExecuted, ErrorCode: "edit_context_ambiguous"}, errors.New("edit context must occur exactly once in the approved read")
	}
	content := base[:index] + newText + base[index+len(oldText):]
	if !rewritePrototypeText(base, content) {
		return tools.Result{Outcome: tools.OutcomeNotExecuted, ErrorCode: "edit_text_unsupported"}, errors.New("edit result exceeds the supported text or line-ending profile")
	}
	return r.runRewritePrototype(ctx, conversation, turn, call, readCall, destination, base, content)
}

func uniqueTextOffset(base, oldText string) (int, bool) {
	if oldText == "" {
		return 0, false
	}
	first := strings.Index(base, oldText)
	if first < 0 || strings.Index(base[first+1:], oldText) >= 0 {
		return 0, false
	}
	return first, true
}

// runRewritePrototype consumes a validated prior-read receipt, presents one
// complete diff approval, and delegates the in-place effect to the trusted
// host worker.
func (r *toolRuntime) runRewritePrototype(ctx context.Context, conversation, turn, call, readCall, destination, base, content string) (tools.Result, error) {
	refused := tools.Result{Outcome: tools.OutcomeNotExecuted, ErrorCode: "rewrite_not_executed"}
	if r == nil || ctx == nil || r.approval == nil || conversation == "" || turn == "" || call == "" || readCall == "" || destination == "" {
		return refused, errReadAuthorityInvalid
	}
	host, ok := r.readAdmission.(rewritePrototypeHost)
	if !ok {
		return refused, errReadAuthorityInvalid
	}
	if !rewritePrototypeText(base, content) {
		return refused, errors.New("unsupported edit size, encoding, or line endings")
	}

	r.readAuthorityMu.Lock()
	receipt := r.rewritePrototypeRead
	epoch := r.readAuthorityEpoch
	currentRevision, _ := r.grants.Snapshot(conversation)
	if !r.filesystemEditingEnabled || receipt.conversationID != conversation || receipt.callID != readCall || receipt.destination != destination ||
		receipt.target == "" || receipt.identity == "" || !time.Now().Before(receipt.expires) ||
		r.readGrantRevision != currentRevision || string(receipt.bytes) != base {
		r.readAuthorityMu.Unlock()
		return refused, errReadAuthorityInvalid
	}
	r.rewritePrototypeRead = privateReadCaptureRecord{}
	if receipt.timer != nil {
		receipt.timer.Stop()
	}
	r.readAuthorityMu.Unlock()
	defer clear(receipt.bytes)

	attempt, err := newReadAuthorityID()
	if err != nil {
		return refused, err
	}
	arguments := []byte(strconv.Quote(attempt))
	diff := rewritePrototypeDiff(receipt.target, destination, base, content)
	invocation := tools.Invocation{ConversationID: conversation, TurnID: turn, ProviderCallID: call, ToolID: rewritePrototypeTool, Arguments: arguments}
	request, err := bindAuthorizationRequest(invocation, permissions.Request{
		ConversationID: conversation, CallID: call, Destination: destination,
		AdmissionBinding: receipt.admission + ":" + attempt, RequireOnceKeys: []string{"edit", "target"},
		Requirements: []permissions.Requirement{
			{Kind: permissions.RequirementAction, Key: "edit", ToolID: string(rewritePrototypeTool), Description: diff, Operation: permissions.OperationWrite, ActionKey: "bounded-rewrite-once"},
			{Kind: permissions.RequirementResource, Key: "target", ToolID: string(rewritePrototypeTool), Description: "Edit this exact file once", Operation: permissions.OperationWrite,
				Resource: &permissions.ResourceRequest{Kind: permissions.ResourceFilesystem, Target: receipt.target, Operation: permissions.OperationWrite}},
		},
	})
	if err != nil {
		return refused, err
	}
	pending, approvalDecision, err := r.beginApproval(request, epoch)
	if err != nil || pending.ID == "" {
		return refused, errors.Join(errReadAuthorityInvalid, err)
	}
	defer func() { _, _ = r.coordinator.Respond(pending.ID, permissions.ApprovalCancel, "") }()
	choice, redirect, err := r.approval.Review(ctx, pending)
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		r.coordinator.CancelConversation(conversation)
		return tools.Result{Outcome: tools.OutcomeCancelled, ErrorCode: "cancelled"}, nil
	}
	if err != nil || choice == "" {
		r.coordinator.CancelConversation(conversation)
		return refused, err
	}
	switch choice {
	case permissions.ApprovalCancel:
		// A user-requested turn cancellation wins even if an independent
		// authority change made this pending approval stale while it was open.
		r.coordinator.CancelConversation(conversation)
		return tools.Result{Outcome: tools.OutcomeCancelled, ErrorCode: "cancelled"}, nil
	case permissions.ApprovalDeny:
		_, responseErr := r.respondEditApproval(pending.ID, choice, "", request, epoch)
		if responseErr != nil {
			return refused, responseErr
		}
		return tools.Result{Outcome: tools.OutcomeNotExecuted, ErrorCode: "edit_denied"}, nil
	case permissions.ApprovalRedirect:
		bounded, valid := boundedRedirect(redirect)
		if !valid || bounded == "" {
			r.coordinator.CancelConversation(conversation)
			return refused, errors.New("edit redirect instruction is invalid")
		}
		response, responseErr := r.respondEditApproval(pending.ID, choice, bounded, request, epoch)
		if responseErr != nil || response.Outcome != permissions.ApprovalRedirected {
			return refused, errors.Join(errReadAuthorityInvalid, responseErr)
		}
		return refused, &filesystemReadRedirectError{instruction: bounded}
	case permissions.ApprovalOnce:
		if redirect != "" {
			r.coordinator.CancelConversation(conversation)
			return refused, errors.New("edit approval included an unexpected redirect")
		}
	default:
		r.coordinator.CancelConversation(conversation)
		return refused, nil
	}

	if !r.readAuthorityEpochCurrent(epoch) || !time.Now().Before(receipt.expires) || ctx.Err() != nil {
		return refused, errReadAuthorityInvalid
	}
	response, err := r.respondEditApproval(pending.ID, choice, redirect, request, epoch)
	if err != nil || response.Outcome != permissions.ApprovalGranted || !response.Decision.Ready() || response.Transition.BeforeRevision != approvalDecision.Revision || response.Transition.Binding != request.Binding {
		return refused, errors.Join(errReadAuthorityInvalid, err)
	}
	r.readAuthorityMu.Lock()
	transition, err := r.consumePermissionLocked(request, response.Transition.AfterRevision, epoch, true)
	if err != nil || len(transition.ConsumedIDs) != len(request.RequireOnceKeys) {
		r.readAuthorityMu.Unlock()
		return refused, errors.Join(errReadAuthorityInvalid, err)
	}
	r.readAuthorityMu.Unlock()

	approvedBytes := []byte(content)
	defer clear(approvedBytes)
	approved := &ApprovedRewritePrototype{
		input: RewritePrototypeInput{
			Conversation: conversation, Root: receipt.root, Target: receipt.target, Identity: receipt.identity, ServiceID: receipt.serviceID, FileRevision: receipt.rewriteRevision,
			RootGeneration: receipt.rootGeneration, PolicyRevision: receipt.policyRevision, CoverageRevision: receipt.coverage,
			Base: receipt.bytes, Content: approvedBytes,
		},
		withCurrent: func(op func() error) error {
			return r.withReadAuthorityGate(epoch, func() error {
				if err := ctx.Err(); err != nil {
					return err
				}
				if !time.Now().Before(receipt.expires) {
					return errReadAuthorityInvalid
				}
				return op()
			})
		},
	}
	result, err := host.ExecuteApprovedRewritePrototype(ctx, approved)
	if currentErr := approved.withCurrent(func() error { return nil }); currentErr != nil {
		// Retain a proven partial effect as a status only. The invalidated
		// attempt cannot publish target details or claim verified completion.
		retired := tools.Result{Outcome: tools.OutcomeUnknown, ErrorCode: "rewrite_result_stale", WarningCode: result.WarningCode}
		switch result.Outcome {
		case tools.OutcomePartial:
			retired = tools.Result{Outcome: tools.OutcomePartial, ErrorCode: "rewrite_partial", WarningCode: result.WarningCode}
		case tools.OutcomeNotExecuted:
			retired = refused
			retired.WarningCode = result.WarningCode
		}
		return retired, errors.Join(err, ctx.Err(), currentErr)
	}
	return result, err
}

func rewritePrototypeText(base, content string) bool {
	convention := func(text string) (string, bool) {
		if len(text) > 64<<10 || !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
			return "", false
		}
		rest := strings.ReplaceAll(text, "\r\n", "")
		switch {
		case strings.ContainsRune(rest, '\r'):
			return "", false
		case strings.Contains(text, "\r\n"):
			return "CRLF", !strings.ContainsRune(rest, '\n')
		case strings.ContainsRune(text, '\n'):
			return "LF", true
		default:
			return "", true
		}
	}
	before, beforeOK := convention(base)
	after, afterOK := convention(content)
	return beforeOK && afterOK && (before == "" || after == "" || before == after)
}

func rewritePrototypeDiff(target, destination, base, content string) string {
	var diff strings.Builder
	fmt.Fprintf(&diff, "Edit %q for %q (%d → %d bytes). Complete diff:\n", target, destination, len(base), len(content))
	for _, side := range []struct{ prefix, text string }{{"-", base}, {"+", content}} {
		for line := range strings.SplitAfterSeq(side.text, "\n") {
			if line != "" {
				fmt.Fprintf(&diff, "%s %s\n", side.prefix, strconv.Quote(line))
			}
		}
	}
	return diff.String()
}
