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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ayeshLK/komposyn/internal/harness/auth"
	"github.com/ayeshLK/komposyn/internal/harness/model"
	"github.com/ayeshLK/komposyn/internal/harness/permissions"
	provider "github.com/ayeshLK/komposyn/plugins/model-provider"
	"github.com/ayeshLK/komposyn/plugins/model-provider/anthropic"
	"github.com/ayeshLK/komposyn/plugins/model-provider/openai"
	"github.com/ayeshLK/komposyn/plugins/tools"
)

type publicationHost struct {
	mu         sync.Mutex
	content    []byte
	reads      int
	rootGen    uint64
	root       string
	target     string
	reference  *ReadExecutionReference
	rejectGate atomic.Bool
	gateCalls  atomic.Int32
}
type publicationAdmission struct {
	metadata FilesystemReadAdmission
	host     *publicationHost
}
type publicationPreparation struct {
	metadata FilesystemReadAdmission
	closed   bool
}

func (h *publicationHost) AdmitFilesystemRead(_ context.Context, invocation tools.Invocation, destination string) (FilesystemReadAdmission, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(invocation.Arguments, &args); err != nil || args.Path == "" {
		return FilesystemReadAdmission{}, errors.New("invalid fixture target")
	}
	return FilesystemReadAdmission{Operation: string(invocation.ToolID), Reference: new(struct{}), ServiceID: "fixture-service", ConversationID: invocation.ConversationID, TurnID: invocation.TurnID, CallID: invocation.ProviderCallID, Root: h.root, Deadline: time.Now().Add(time.Minute), AdmissionBinding: "synthetic-admission", Target: args.Path, Class: "ordinary", Identity: "fixture-object-1", RootGeneration: h.rootGen, PolicyRevision: 1, CoverageRevision: 1, Destination: destination}, nil
}
func (h *publicationHost) PrepareAdmittedFilesystemRead(_ context.Context, admission FilesystemReadAdmission, _ uint64) (FilesystemReadPreparation, error) {
	return &publicationPreparation{metadata: admission}, nil
}
func (h *publicationHost) CloseFilesystemReadAdmission(context.Context, FilesystemReadAdmission) error {
	return nil
}
func (h *publicationHost) ValidateFilesystemRoot(ctx context.Context, root string) (string, error) {
	return CanonicalFilesystemRoot(ctx, root)
}
func (h *publicationHost) InvalidateFilesystemRoot(_ context.Context, transition FilesystemRootTransition) error {
	h.root, h.rootGen = transition.Root, transition.Generation
	return nil
}
func (h *publicationHost) BackendStatus() (bool, string) { return true, "synthetic fixture" }
func (h *publicationHost) FixedCreationScopeStatus() FixedCreationScopeStatus {
	return FixedCreationScopeStatus{StartupDirectory: h.root, State: "identity-retained"}
}

type listingPublicationHost struct{ *publicationHost }

func (*listingPublicationHost) DirectoryListingAvailable() bool { return true }

type aggregateListingPublicationHost struct{ listingPublicationHost }

func (h *aggregateListingPublicationHost) AdmitFilesystemRead(ctx context.Context, invocation tools.Invocation, destination string) (FilesystemReadAdmission, error) {
	admission, err := h.publicationHost.AdmitFilesystemRead(ctx, invocation, destination)
	if err != nil {
		return FilesystemReadAdmission{}, err
	}
	if invocation.ToolID == tools.ReadFileID {
		admission.RewriteRevision = "observed-revision"
	}
	if invocation.ToolID == tools.ListFilesID {
		admission.Listing, err = tools.ParseListFiles(invocation.Arguments)
	}
	return admission, err
}

type advancedListingPublicationHost struct{ listingPublicationHost }

func (*advancedListingPublicationHost) DirectoryListingOptionsAvailable() bool { return true }

type searchPublicationHost struct{ *publicationHost }

func (*searchPublicationHost) SearchFilesAvailable() bool { return true }

func (h *searchPublicationHost) AdmitFilesystemRead(ctx context.Context, invocation tools.Invocation, destination string) (FilesystemReadAdmission, error) {
	search, err := tools.ParseSearchFiles(invocation.Arguments)
	if err != nil {
		return FilesystemReadAdmission{}, err
	}
	admission, err := h.publicationHost.AdmitFilesystemRead(ctx, invocation, destination)
	if err != nil {
		return FilesystemReadAdmission{}, err
	}
	admission.Search = search
	return admission, nil
}

type failedSearchPublicationHost struct {
	*searchPublicationHost
	executions int
}

func (h *failedSearchPublicationHost) ExecuteAdmittedFilesystemRead(ctx context.Context, _ FilesystemReadAdmission, preparation FilesystemReadPreparation, _ *ReadExecutionReference, authority FilesystemReadExecutionAuthority) (*PrivateReadCapture, error) {
	h.executions++
	if err := authority.Claim(); err != nil {
		return nil, err
	}
	if err := preparation.Close(ctx); err != nil {
		return nil, err
	}
	return nil, ErrFilesystemReadFailed
}

func (h *publicationHost) WithFilesystemReadPublicationCurrent(ctx context.Context, conversationID, root string, generation, policy, coverage uint64, operation func() error) error {
	h.gateCalls.Add(1)
	if err := ctx.Err(); err != nil {
		return err
	}
	if h.rejectGate.Load() {
		return ErrFilesystemRootStale
	}
	if conversationID == "" || root != h.root || generation != h.rootGen || policy != 1 || coverage != 1 {
		return ErrFilesystemRootStale
	}
	return operation()
}

type blockingPublicationOAuthResolver struct {
	store   auth.Store
	mu      sync.Mutex
	started chan struct{}
	release chan struct{}
	block   bool
}

func (*blockingPublicationOAuthResolver) Provider() string    { return "openai" }
func (*blockingPublicationOAuthResolver) Method() auth.Method { return auth.MethodOAuth }
func (r *blockingPublicationOAuthResolver) Resolve(ctx context.Context, id string) (auth.Profile, string, error) {
	r.mu.Lock()
	block := r.block
	r.block = false
	r.mu.Unlock()
	if block {
		close(r.started)
		select {
		case <-r.release:
		case <-ctx.Done():
			return auth.Profile{}, "", ctx.Err()
		}
	}
	profile, err := r.store.Get(id)
	return profile, "publication-fixture-token", err
}

func newPublicationOAuthChat(t *testing.T, fp *publicationProvider, host *publicationHost, resolver *blockingPublicationOAuthResolver) *Chat {
	t.Helper()
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	registry := auth.NewRegistry()
	if err := registry.Register("openai", auth.MethodOAuth, resolver); err != nil {
		t.Fatal(err)
	}
	config := publicationReadRuntimeConfig(ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	}), host)
	chat := NewChatWithToolRuntime(providers, resolver.store, registry, config)
	profile, err := resolver.store.Get("profile")
	if err != nil {
		t.Fatal(err)
	}
	selected := model.Model{Provider: provider.OpenAI, ProfileID: profile.ID, ProfileLabel: profile.Label, ID: "chat-model", DisplayName: "Chat Model", Compatibility: provider.CompatibilitySupported, ProfileVersion: model.ProfileVersion(profile, "publication-fixture-token")}
	chat.selected = &selected
	host.root = filepath.Dir(fp.target)
	if err := chat.SelectFilesystemRoot(context.Background(), filepath.Dir(fp.target)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(chat.Close)
	return chat
}

func TestStage5LaterTurnSensitiveHistoryStillUsesHostPublicationGate(t *testing.T) {
	const sentinel = "later-turn-sensitive-history-sentinel"
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte(sentinel), root: filepath.Dir(fp.target), target: fp.target}
	config := publicationReadRuntimeConfig(ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	}), host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	t.Cleanup(chat.Close)
	if turn, err := chat.Send(context.Background(), "read the fixture", nil); err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("initial sensitive turn=%+v err=%v", turn, err)
	}
	if !chat.historySensitive || !strings.Contains(providerMessagesText(chat.history), sentinel) {
		t.Fatal("fixture did not establish sensitive continuation history")
	}
	host.rejectGate.Store(true)
	turn, err := chat.Send(context.Background(), "continue discussing the file", nil)
	if turn.Outcome != provider.OutcomeInterrupted || err == nil {
		t.Fatalf("blocked continuation turn=%+v err=%v; want an interrupted turn with a gate refusal", turn, err)
	}
	if got := len(fp.captured()); got != 2 {
		t.Fatalf("provider accepted %d requests; blocked later turn must not dispatch", got)
	}
	if host.gateCalls.Load() < 3 {
		t.Fatalf("publication gate calls=%d; expected both initial disclosures and later-turn replay", host.gateCalls.Load())
	}
}

func TestStage5InvalidationAfterHistorySnapshotCannotReclassifyDraft(t *testing.T) {
	const sentinel = "retired-snapshot-must-not-be-redisclosed"
	store := auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}
	hostID, err := store.EnsureHostID()
	if err != nil {
		t.Fatal(err)
	}
	revision, err := auth.NewOAuthRevision()
	if err != nil {
		t.Fatal(err)
	}
	profile := auth.Profile{ID: "profile", Provider: "openai", Label: "Fixture", Revision: revision, Auth: auth.AuthConfig{Type: "oauth", OAuth: &auth.OAuthCredential{ClientID: "fixture-client", Issuer: "https://auth.openai.com", Subject: "fixture-subject", HostID: hostID, IDToken: "synthetic-id", AccessToken: "synthetic-access", RefreshToken: "synthetic-refresh", TokenType: "Bearer", Scopes: []string{"chatgpt.tokens.use.direct"}, ExpiresAt: time.Now().Add(time.Hour)}}}
	if err := store.AddOAuth(profile); err != nil {
		t.Fatal(err)
	}
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
	root := filepath.Dir(fp.target)
	host := &publicationHost{content: []byte(sentinel), root: root, target: fp.target}
	resolver := &blockingPublicationOAuthResolver{store: store, started: make(chan struct{}), release: make(chan struct{})}
	chat := newPublicationOAuthChat(t, fp, host, resolver)
	if turn, err := chat.Send(context.Background(), "read the fixture", nil); err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("initial sensitive turn=%+v err=%v", turn, err)
	}
	if !chat.historySensitive || !strings.Contains(providerMessagesText(chat.history), sentinel) {
		t.Fatal("fixture did not establish sensitive continuation history")
	}
	resolver.mu.Lock()
	resolver.block = true
	resolver.mu.Unlock()
	done := make(chan Turn, 1)
	go func() {
		turn, _ := chat.Send(context.Background(), "continue after the snapshot", nil)
		done <- turn
	}()
	select {
	case <-resolver.started:
	case <-time.After(2 * time.Second):
		t.Fatal("send did not pause in credential resolution after taking its history snapshot")
	}
	if _, err := chat.ClearToolGrants(); err != nil {
		t.Fatalf("clear during credential resolution: %v", err)
	}
	if chat.historySensitive || len(chat.history) != 0 {
		t.Fatal("invalidation did not retire committed sensitive history")
	}
	close(resolver.release)
	select {
	case turn := <-done:
		if turn.Outcome != provider.OutcomeInterrupted {
			t.Fatalf("retired draft outcome=%s, want interrupted", turn.Outcome)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("send remained blocked after credential resolution was released")
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("provider accepted %d requests after invalidation; want only the initial disclosure cycle", len(requests))
	}
	for _, request := range requests {
		if strings.Contains(providerMessagesText(request.Messages), "continue after the snapshot") {
			t.Fatal("stale user draft was dispatched after its sensitive history was retired")
		}
	}
}
func (p *publicationPreparation) Metadata() FilesystemReadAdmission { return p.metadata }
func (p *publicationPreparation) WithAuthorityCommit(ctx context.Context, commit func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return commit()
}
func (p *publicationPreparation) Close(context.Context) error { p.closed = true; return nil }
func (h *publicationHost) ExecuteAdmittedFilesystemRead(ctx context.Context, admission FilesystemReadAdmission, preparation FilesystemReadPreparation, reference *ReadExecutionReference, authority FilesystemReadExecutionAuthority) (*PrivateReadCapture, error) {
	h.reference = reference
	if err := authority.Claim(); err != nil {
		return nil, err
	}
	var capture *PrivateReadCapture
	err := authority.WithCurrent(func() error {
		h.mu.Lock()
		h.reads++
		content := append([]byte(nil), h.content...)
		h.mu.Unlock()
		var err error
		capture, err = authority.Stage(admission, FilesystemReadExecutionResult{Outcome: tools.OutcomeSucceeded, Bytes: content, ServiceID: admission.ServiceID, AdmissionBinding: admission.AdmissionBinding, AuthorizationBinding: authority.AuthorizationBinding(), Identity: admission.Identity, RootGeneration: admission.RootGeneration, PolicyRevision: admission.PolicyRevision, CoverageRevision: admission.CoverageRevision, Destination: admission.Destination, ReadStarted: true, WorkerJoined: true, CapabilitiesRetired: true})
		return err
	})
	closeErr := preparation.Close(ctx)
	return capture, errors.Join(err, closeErr)
}

func selectPublicationRoot(t *testing.T, chat *Chat, host *publicationHost, root string) {
	t.Helper()
	host.root = root
	if err := chat.SelectFilesystemRoot(context.Background(), root); err != nil {
		t.Fatalf("select fixture root: %v", err)
	}
}

func publicationTarget(t *testing.T, name string) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "synthetic")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	canonicalRoot, err := CanonicalFilesystemRoot(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(canonicalRoot, name)
}

func registerPublicationReadTool(t *testing.T, chat *Chat) {
	t.Helper()
	if chat == nil || chat.toolRuntime == nil {
		t.Fatal("publication fixture has no tool runtime")
	}
	if err := chat.toolRuntime.registry.Register(readFileTool{}); err != nil {
		t.Fatal(err)
	}
}

func publicationReadRuntimeConfig(approval ToolApprovalInteraction, host *publicationHost) ToolRuntimeConfig {
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	})
	return BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
}

type publicationProvider struct {
	*fakeProvider
	mu2             sync.Mutex
	calls           int
	seen            []string
	blockResponse   bool
	target          string
	toolID          tools.ID
	callArguments   json.RawMessage
	toolBatch       []provider.ToolCall
	toolBatches     [][]provider.ToolCall
	editAfterRead   bool
	editNewText     string
	responseStarted chan struct{}
	releaseResponse chan struct{}
}

type editablePublicationHost struct {
	*publicationHost
	target  string
	base    string
	content string
	effects int
}

func (h *editablePublicationHost) AdmitFilesystemRead(ctx context.Context, invocation tools.Invocation, destination string) (FilesystemReadAdmission, error) {
	admission, err := h.publicationHost.AdmitFilesystemRead(ctx, invocation, destination)
	if err == nil {
		admission.RewriteRevision = "observed-revision"
	}
	return admission, err
}

func (h *editablePublicationHost) ExecuteApprovedRewritePrototype(_ context.Context, approved *ApprovedRewritePrototype) (tools.Result, error) {
	input, release, err := approved.Claim()
	if err != nil {
		return tools.Result{Outcome: tools.OutcomeNotExecuted}, err
	}
	if input.Target != h.target || string(input.Base) != h.base || string(input.Content) != h.content {
		return tools.Result{Outcome: tools.OutcomeNotExecuted}, errors.New("wrong approved edit input")
	}
	err = release(func() error { h.effects++; return nil })
	return tools.Result{Outcome: tools.OutcomeSucceeded}, err
}

func (p *publicationProvider) RouteCapabilities(method provider.AuthMethod) provider.RouteCapabilities {
	if method == provider.AuthOAuth || method == provider.AuthAPIKey {
		return provider.RouteCapabilities{ClientTools: provider.SupportSupported}
	}
	return provider.RouteCapabilities{ClientTools: provider.SupportUnknown}
}

func (*publicationHost) InvalidateFilesystemReadExecutions(string) error { return nil }
func (*publicationHost) SetFilesystemReadInvalidator(func(string))       {}

func (p *publicationProvider) StreamChat(ctx context.Context, request provider.ChatRequest, delta func(string)) (provider.Result, error) {
	p.fakeProvider.mu.Lock()
	p.fakeProvider.requests = append(p.fakeProvider.requests, request)
	p.fakeProvider.mu.Unlock()
	p.mu2.Lock()
	p.calls++
	call := p.calls
	p.seen = append(p.seen, providerMessagesText(request.Messages))
	p.mu2.Unlock()
	if call <= len(p.toolBatches) || call == 1 {
		toolCalls := p.toolBatch
		if call <= len(p.toolBatches) {
			toolCalls = p.toolBatches[call-1]
		}
		if len(toolCalls) > 0 {
			toolCalls := append([]provider.ToolCall(nil), toolCalls...)
			native := make([]json.RawMessage, 0, len(toolCalls))
			for index, toolCall := range toolCalls {
				arguments, _ := json.Marshal(string(toolCall.Arguments))
				raw, _ := json.Marshal(map[string]any{"type": "function_call", "id": fmt.Sprintf("item-%d", index), "call_id": toolCall.CallID, "name": string(toolCall.ToolID), "arguments": json.RawMessage(arguments), "status": "completed"})
				native = append(native, raw)
			}
			return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionToolCalls, Text: "Reading.", Native: native, ToolCalls: toolCalls}, nil
		}
		toolID := p.toolID
		if toolID == "" {
			toolID = tools.ReadFileID
		}
		args := append(json.RawMessage(nil), p.callArguments...)
		if len(args) == 0 {
			args, _ = json.Marshal(map[string]string{"path": p.target})
		}
		nativeArgs, _ := json.Marshal(string(args))
		callID := "read-1"
		if toolID == tools.ListFilesID {
			callID = "list-1"
		}
		raw := json.RawMessage(`{"type":"function_call","id":"item-` + string(toolID) + `","call_id":"` + callID + `","name":"` + string(toolID) + `","arguments":` + string(nativeArgs) + `,"status":"completed"}`)
		return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionToolCalls, Text: "Inspecting.", Native: []json.RawMessage{raw}, ToolCalls: []provider.ToolCall{{CallID: callID, ToolID: toolID, Arguments: args}}}, nil
	}
	if p.editAfterRead && call == 2 {
		readCallID := ""
		for _, message := range request.Messages {
			if message.Role == provider.RoleTool && message.ToolResult != nil {
				var result struct {
					ReadCallID string `json:"read_call_id"`
				}
				if err := json.Unmarshal([]byte(message.ToolResult.Content), &result); err == nil && result.ReadCallID != "" {
					readCallID = result.ReadCallID
				}
			}
		}
		if readCallID == "" {
			return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeUnsupported}, errors.New("provider did not receive read_call_id")
		}
		args, _ := json.Marshal(tools.EditFileInput{ReadCallID: readCallID, OldText: "original contents", NewText: p.editNewText})
		nativeArgs, _ := json.Marshal(string(args))
		raw := json.RawMessage(`{"type":"function_call","id":"item-edit","call_id":"edit-call","name":"apply_patch","arguments":` + string(nativeArgs) + `,"status":"completed"}`)
		return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionToolCalls, Text: "Proposing edit.", Native: []json.RawMessage{raw}, ToolCalls: []provider.ToolCall{{CallID: "edit-call", ToolID: tools.CreateFileID, Arguments: args}}}, nil
	}
	if p.blockResponse {
		close(p.responseStarted)
		<-p.releaseResponse
	}
	if delta != nil {
		delta("derived answer")
	}
	return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionFinal, Text: "derived answer", Native: []json.RawMessage{json.RawMessage(`{"type":"message","content":"derived answer"}`)}, Usage: provider.Usage{Known: true, InputTokens: 4, OutputTokens: 2}}, nil
}
func providerMessagesText(messages []provider.Message) string {
	b, _ := json.Marshal(messages)
	return string(b)
}

func TestStage5ReadPublicationAndSameContextReplay(t *testing.T) {
	const sentinel = "stage5-private-synthetic-sentinel"
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	store := auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}
	host := &publicationHost{content: []byte(sentinel), root: filepath.Dir(fp.target), target: fp.target}
	var pendingApproval permissions.PendingApproval
	config := publicationReadRuntimeConfig(ToolApprovalFunc(func(_ context.Context, pending permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		pendingApproval = pending
		return permissions.ApprovalOnce, "", nil
	}), host)
	chat := NewChatWithToolRuntime(providers, store, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "summarize the file", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("first turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("requests=%d", len(requests))
	}
	if !strings.Contains(requests[0].Instructions, "read_file relative paths are resolved against the working directory") || !strings.Contains(requests[0].Instructions, "No filesystem write") || strings.Contains(requests[0].Instructions, "For editing") || strings.Contains(requests[0].Instructions, "copy that exact ID into apply_patch") {
		t.Fatalf("read-only route received mismatched edit instructions: %q", requests[0].Instructions)
	}
	if strings.Contains(providerMessagesText(requests[0].Messages), sentinel) {
		t.Fatal("private bytes appeared before the read completed")
	}
	if !strings.Contains(providerMessagesText(requests[1].Messages), sentinel) {
		t.Fatal("approved capture was not disclosed at provider handoff")
	}
	if len(turn.ToolActivities) == 0 || !strings.Contains(turn.ToolActivities[0].Message, "disclosed at provider handoff") {
		t.Fatalf("activity did not distinguish disclosure commitment: %+v", turn.ToolActivities)
	}
	host.mu.Lock()
	reads := host.reads
	host.mu.Unlock()
	if reads != 1 {
		t.Fatalf("read executions=%d", reads)
	}
	if len(pendingApproval.Request.Requirements) != 2 || pendingApproval.Request.Requirements[1].Resource == nil || pendingApproval.Request.Requirements[1].Resource.Target != fp.target || !strings.Contains(pendingApproval.Request.Requirements[0].Description, "send its contents to openai/") || !strings.Contains(pendingApproval.Request.Requirements[0].Description, "using auth profile profile") || !strings.Contains(pendingApproval.Request.Requirements[1].Description, "may include credentials or sensitive data") || !strings.Contains(pendingApproval.Request.Requirements[1].Description, "may recur") || !strings.Contains(pendingApproval.Request.Requirements[1].Description, "one read only") {
		t.Fatalf("approval omitted exact target/destination/disclosure: %+v", pendingApproval.Request)
	}
	if !chat.historySensitive || !strings.Contains(providerMessagesText(chat.history), sentinel) {
		t.Fatal("committed sensitive continuation missing from in-memory history")
	}
	if turn, err = chat.Send(context.Background(), "explain further", nil); err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("replay turn=%+v err=%v", turn, err)
	}
	requests = fp.captured()
	if len(requests) != 3 || !strings.Contains(providerMessagesText(requests[2].Messages), sentinel) {
		t.Fatal("same-context replay did not use committed bytes")
	}
	host.mu.Lock()
	reads = host.reads
	host.mu.Unlock()
	if reads != 1 {
		t.Fatalf("context replay repeated read: %d", reads)
	}
	if err := chat.RevokeReadExecution(host.reference); err != nil {
		t.Fatalf("revoke consumed read: %v", err)
	}
	if chat.historySensitive || len(chat.history) != 0 {
		t.Fatal("consumed-operation revocation did not retire continuation")
	}
	for _, turn := range chat.Snapshot().Turns {
		if strings.Contains(turn.Text, sentinel) {
			t.Fatal("retired derived text remained in snapshot")
		}
	}
}

func TestDirectoryListingOnceApprovalContinuesToSelectedProvider(t *testing.T) {
	root := t.TempDir()
	listing := `{"names":["visible.go"],"examined":1,"incomplete":false}`
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: root, toolID: tools.ListFilesID}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte(listing), root: root, target: root}
	var approval permissions.PendingApproval
	config := publicationReadRuntimeConfig(ToolApprovalFunc(func(_ context.Context, pending permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		approval = pending
		return permissions.ApprovalOnce, "", nil
	}), host)
	if err := config.Registry.Register(listFilesTool{}); err != nil {
		t.Fatal(err)
	}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, root)
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "list this directory", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("listing turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) == 0 || !strings.Contains(requests[0].Instructions, "one approved directory only (nonrecursive)") || strings.Contains(requests[0].Instructions, "Explicit options control recursion") {
		t.Fatalf("provider instructions do not match the nonrecursive-only schema: %+v", requests)
	}
	if len(requests) != 2 || !strings.Contains(providerMessagesText(requests[1].Messages), "visible.go") {
		t.Fatalf("approved listing did not continue to selected provider: requests=%d activity=%+v approval=%+v hostReads=%d messages=%s", len(requests), turn.ToolActivities, approval.Request, host.reads, providerMessagesText(requests[1].Messages))
	}
	if len(approval.Request.Requirements) != 2 || approval.Request.Requirements[1].Resource == nil || approval.Request.Requirements[1].Resource.Target != root || approval.Request.Destination == "" || approval.Request.Requirements[1].Key != "directory_listing_disclosure" || !strings.Contains(approval.Request.Requirements[1].Description, "recursive=false") || !strings.Contains(approval.Request.Requirements[1].Description, "openai/model-a using auth profile profile") {
		t.Fatalf("approval did not identify the exact directory and provider disclosure: %+v", approval.Request)
	}
	if host.reads != 1 || len(turn.ToolActivities) != 1 || turn.ToolActivities[0].Outcome != tools.OutcomeSucceeded {
		t.Fatalf("listing executions/activity=%d/%+v", host.reads, turn.ToolActivities)
	}
}

func TestSearchFilesOnceApprovalBindsOptionsAndContinuesToSelectedProvider(t *testing.T) {
	root := t.TempDir()
	searchResult := `{"matches":[{"path":"nested/notes.go","line":2,"snippet":"needle in a synthetic fixture"}],"incomplete":false}`
	argumentBytes, err := json.Marshal(tools.SearchFilesInput{Path: root, Query: "needle", Recursive: true, IncludeHidden: true, NameGlobs: []string{"*.go"}})
	if err != nil {
		t.Fatal(err)
	}
	arguments := json.RawMessage(argumentBytes)
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: root, toolID: tools.SearchFilesID, callArguments: arguments}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	base := &publicationHost{content: []byte(searchResult), root: root, target: root}
	host := &searchPublicationHost{publicationHost: base}
	var approval permissions.PendingApproval
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	})
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(ToolApprovalFunc(func(_ context.Context, pending permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		approval = pending
		return permissions.ApprovalOnce, "", nil
	}), clarification, host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, base, root)
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "search this directory", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("search turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("provider requests=%d, want initial and search continuation", len(requests))
	}
	definitions, _ := json.Marshal(requests[0].Tools)
	if !strings.Contains(string(definitions), string(tools.SearchFilesID)) || !strings.Contains(string(definitions), "query") {
		t.Fatalf("search schema was not advertised: %s", definitions)
	}
	continuation := providerMessagesText(requests[1].Messages)
	if !strings.Contains(continuation, "nested/notes.go") || !strings.Contains(continuation, "needle in a synthetic fixture") {
		t.Fatalf("approved search result did not reach selected provider: %s", continuation)
	}
	if len(approval.Request.Requirements) != 2 || approval.Request.Requirements[1].Resource == nil || approval.Request.Requirements[1].Resource.Target != root || approval.Request.Destination == "" {
		t.Fatalf("search approval omitted target or provider destination: %+v", approval.Request)
	}
	description := approval.Request.Requirements[1].Description
	for _, want := range []string{root, `"needle"`, "recursive=true", "include_hidden=true", "include_ignored=false", `name_globs=["*.go"]`, "openai/model-a using auth profile profile"} {
		if !strings.Contains(description, want) {
			t.Fatalf("search approval omits %q: %s", want, description)
		}
	}
	if base.reads != 1 || len(turn.ToolActivities) != 1 || turn.ToolActivities[0].Outcome != tools.OutcomeSucceeded {
		t.Fatalf("search executions/activity=%d/%+v", base.reads, turn.ToolActivities)
	}
}

func TestSearchKnownFailureContinuesWithSanitizedToolResult(t *testing.T) {
	root := t.TempDir()
	arguments, err := json.Marshal(tools.SearchFilesInput{Path: root, Query: "synthetic-query", Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: root, toolID: tools.SearchFilesID, callArguments: arguments}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	base := &publicationHost{root: root, target: root}
	host := &failedSearchPublicationHost{searchPublicationHost: &searchPublicationHost{publicationHost: base}}
	var approvals atomic.Int32
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		approvals.Add(1)
		return permissions.ApprovalOnce, "", nil
	}), ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	}), host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, base, root)
	t.Cleanup(chat.Close)
	chat.mu.Lock()
	conversationID := chat.conversationID
	grants := chat.toolRuntime.grants
	chat.mu.Unlock()
	beforeRevision, beforeGrants := grants.Snapshot(conversationID)
	if len(beforeGrants) != 0 {
		t.Fatalf("preexisting once grants=%d, want none", len(beforeGrants))
	}

	turn, err := chat.Send(context.Background(), "search this directory", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("known failed search turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 || approvals.Load() != 1 || host.executions != 1 {
		t.Fatalf("requests=%d approvals=%d executions=%d; want one tool invocation and one safe continuation", len(requests), approvals.Load(), host.executions)
	}
	var toolResult string
	for _, message := range requests[1].Messages {
		if message.Role == provider.RoleTool && message.ToolResult != nil && message.ToolResult.CallID == "read-1" {
			toolResult = message.ToolResult.Content
			break
		}
	}
	if toolResult == "" {
		t.Fatal("safe continuation omitted the correlated search tool result")
	}
	var envelope struct {
		Outcome string `json:"outcome"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal([]byte(toolResult), &envelope); err != nil || envelope.Outcome != string(tools.OutcomeFailed) || envelope.Content != "Filesystem request failed; no names or contents were disclosed." {
		t.Fatalf("known failure continuation=%q decoded=%+v err=%v", toolResult, envelope, err)
	}
	if len(turn.ToolActivities) != 1 || turn.ToolActivities[0].Outcome != tools.OutcomeFailed {
		t.Fatalf("known failed search activity=%+v", turn.ToolActivities)
	}
	afterRevision, afterGrants := grants.Snapshot(conversationID)
	if afterRevision != beforeRevision+2 || len(afterGrants) != 0 {
		t.Fatalf("once grant revision=%d→%d remaining=%d; want approval+consumption and no reusable grant", beforeRevision, afterRevision, len(afterGrants))
	}
}

func TestSearchFilesDenialDoesNotExecuteOrDisclose(t *testing.T) {
	root := t.TempDir()
	secret := "private synthetic search result"
	arguments, err := json.Marshal(tools.SearchFilesInput{Path: root, Query: "private"})
	if err != nil {
		t.Fatal(err)
	}
	fp := &publicationProvider{
		fakeProvider:  &fakeProvider{id: provider.OpenAI},
		target:        root,
		toolID:        tools.SearchFilesID,
		callArguments: json.RawMessage(arguments),
	}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	base := &publicationHost{content: []byte(secret), root: root, target: root}
	host := &searchPublicationHost{publicationHost: base}
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalDeny, "synthetic denial", nil
	}), ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	}), host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, base, root)
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "search this directory", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("denied search turn=%+v err=%v", turn, err)
	}
	if base.reads != 0 {
		t.Fatalf("host execution count=%d after denial, want zero", base.reads)
	}
	for _, request := range fp.captured() {
		if strings.Contains(providerMessagesText(request.Messages), secret) {
			t.Fatal("denied search result reached provider")
		}
	}
}

func TestDirectoryListingProviderInstructionsMatchAdvertisedOptions(t *testing.T) {
	for _, optionsAvailable := range []bool{false, true} {
		t.Run(map[bool]string{false: "nonrecursive-only", true: "advanced-options"}[optionsAvailable], func(t *testing.T) {
			root := t.TempDir()
			fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: root, toolID: tools.ListFilesID}
			providers, err := model.NewRegistry(fp)
			if err != nil {
				t.Fatal(err)
			}
			base := &publicationHost{content: []byte(`{"names":[],"examined":0,"incomplete":false}`), root: root, target: root}
			var host FilesystemReadCompositionHost = &listingPublicationHost{publicationHost: base}
			if optionsAvailable {
				host = &advancedListingPublicationHost{listingPublicationHost: listingPublicationHost{publicationHost: base}}
			}
			approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return permissions.ApprovalOnce, "", nil
			})
			clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
				return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
			})
			config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
			chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
			if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
				t.Fatal(err)
			}
			selectFirst(t, chat)
			selectPublicationRoot(t, chat, base, root)
			t.Cleanup(chat.Close)
			turn, err := chat.Send(context.Background(), "list this directory", nil)
			if err != nil || turn.Outcome != provider.OutcomeCompleted {
				t.Fatalf("listing turn=%+v err=%v", turn, err)
			}
			requests := fp.captured()
			if len(requests) != 2 {
				t.Fatalf("provider requests=%d, want initial and listing continuation", len(requests))
			}
			instructions := requests[0].Instructions
			if optionsAvailable {
				if !strings.Contains(instructions, "Explicit options control recursion, hidden/ignored inclusion, and basename globs") {
					t.Fatalf("advanced schema lacked matching option instructions: %s", instructions)
				}
			} else if !strings.Contains(instructions, "one approved directory only (nonrecursive)") || strings.Contains(instructions, "Explicit options control recursion") {
				t.Fatalf("basic schema received unsupported option instructions: %s", instructions)
			}
		})
	}
}

func TestDirectoryListingDenialAndCancellationDoNotExecute(t *testing.T) {
	for _, test := range []struct {
		name         string
		choice       permissions.ApprovalChoice
		wantRequests int
		outcome      tools.Outcome
	}{
		{name: "denied", choice: permissions.ApprovalDeny, wantRequests: 2, outcome: tools.OutcomeDeclined},
		{name: "cancelled", choice: permissions.ApprovalCancel, wantRequests: 1, outcome: tools.OutcomeCancelled},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: root, toolID: tools.ListFilesID}
			providers, err := model.NewRegistry(fp)
			if err != nil {
				t.Fatal(err)
			}
			host := &publicationHost{content: []byte(`{"names":["sensitive-name"],"examined":1,"incomplete":false}`), root: root, target: root}
			approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return test.choice, "", nil
			})
			config := publicationReadRuntimeConfig(approval, host)
			if err := config.Registry.Register(listFilesTool{}); err != nil {
				t.Fatal(err)
			}
			chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
			t.Cleanup(chat.Close)
			if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
				t.Fatal(err)
			}
			selectFirst(t, chat)
			selectPublicationRoot(t, chat, host, root)
			turn, _ := chat.Send(context.Background(), "list the directory", nil)
			if len(turn.ToolActivities) != 1 || turn.ToolActivities[0].Outcome != test.outcome {
				t.Fatalf("listing activity=%+v", turn.ToolActivities)
			}
			requests := fp.captured()
			if len(requests) != test.wantRequests {
				t.Fatalf("provider requests=%d want=%d", len(requests), test.wantRequests)
			}
			if host.reads != 0 {
				t.Fatalf("directory execution count=%d after %s", host.reads, test.name)
			}
			if test.name == "denied" && strings.Contains(providerMessagesText(requests[1].Messages), "sensitive-name") {
				t.Fatal("denied listing name was disclosed")
			}
		})
	}
}

func TestStage5EmptyReadPublishesAndReplaysInSameContext(t *testing.T) {
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "empty.txt")}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{root: filepath.Dir(fp.target), target: fp.target}
	config := ToolRuntimeConfig{Registry: tools.NewRegistry(), Authorizer: &fixtureAuthorizer{}, Enforcer: ToolEnforcerFunc(func(context.Context, tools.Tool, tools.Invocation, permissions.Request) (tools.Result, error) {
		return tools.Result{}, nil
	}), Approval: ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	}), ReadAdmission: host, RootHost: host, Grants: permissions.NewMemoryStore()}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	registerPublicationReadTool(t, chat)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "summarize the empty file", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("first turn=%+v err=%v", turn, err)
	}
	if !chat.historySensitive || len(chat.toolRuntime.readContinuations) != 1 {
		t.Fatal("empty disclosure provenance was rejected")
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("requests=%d", len(requests))
	}
	body := providerMessagesText(requests[1].Messages)
	if !strings.Contains(body, `"CallID":"read-1"`) || !strings.Contains(body, `\"outcome\":\"succeeded\"`) || !strings.Contains(body, `\"content\":\"\"`) {
		t.Fatalf("empty result envelope missing or malformed: %s", body)
	}
	if turn, err = chat.Send(context.Background(), "explain the empty result", nil); err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("replay turn=%+v err=%v", turn, err)
	}
	requests = fp.captured()
	if len(requests) != 3 || !strings.Contains(providerMessagesText(requests[2].Messages), `"CallID":"read-1"`) {
		t.Fatal("empty read continuation did not replay in its original context")
	}
	host.mu.Lock()
	reads := host.reads
	host.mu.Unlock()
	if reads != 1 {
		t.Fatalf("empty read was re-executed: %d", reads)
	}
}

func TestProductionCatalogDoesNotAdvertiseReadFile(t *testing.T) {
	fp := &fakeProvider{id: provider.OpenAI}
	chat, _ := makeChat(t, fp)
	selectFirst(t, chat)
	t.Cleanup(chat.Close)
	selection := *chat.selected
	if chat.toolRuntime != nil {
		if _, ok := chat.toolRuntime.registry.Lookup(tools.ReadFileID); ok {
			t.Fatal("text-only chat unexpectedly registered read_file")
		}
	}
	if selection.ID == "" {
		t.Fatal("model selection missing")
	}
}

func TestFilesystemReadAvailabilityTracksModelRouteBackendAndRoot(t *testing.T) {
	t.Run("no model selected", func(t *testing.T) {
		chat, _ := makeChat(t, &fakeProvider{id: provider.OpenAI})
		defer chat.Close()
		if got := chat.Snapshot().FilesystemReadAvailability.State; got != "no_model" {
			t.Fatalf("availability state=%q, want no_model", got)
		}
		if got := chat.Snapshot().FilesystemReadAvailability.Reason; !strings.Contains(got, "/model") {
			t.Fatalf("no-model recovery guidance=%q", got)
		}
	})

	t.Run("unsupported provider route", func(t *testing.T) {
		fp := &unsupportedPublicationProvider{publicationProvider: &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}}}
		chat := newAvailabilityChat(t, fp, &publicationHost{root: t.TempDir()})
		defer chat.Close()
		if got := chat.Snapshot().FilesystemReadAvailability.State; got != "unsupported_route" {
			t.Fatalf("availability state=%q, want unsupported_route", got)
		}
		if got := chat.Snapshot().FilesystemReadAvailability.Reason; !strings.Contains(got, "route") {
			t.Fatalf("route recovery guidance=%q", got)
		}
	})

	t.Run("backend unavailable", func(t *testing.T) {
		host := &unavailablePublicationHost{publicationHost: &publicationHost{root: t.TempDir()}}
		chat := newAvailabilityChat(t, &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}}, host)
		defer chat.Close()
		if got := chat.Snapshot().FilesystemReadAvailability.State; got != "backend_unavailable" {
			t.Fatalf("availability state=%q, want backend_unavailable", got)
		}
		if got := chat.Snapshot().FilesystemReadAvailability.Reason; !strings.Contains(got, "backend is unavailable") || strings.Contains(got, host.root) {
			t.Fatalf("safe backend recovery reason=%q", got)
		}
	})

	t.Run("root needed then available", func(t *testing.T) {
		fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}}
		root := t.TempDir()
		host := &publicationHost{root: root}
		chat := newAvailabilityChat(t, fp, host)
		defer chat.Close()
		if got := chat.Snapshot().FilesystemReadAvailability.State; got != "working_directory_unavailable" {
			t.Fatalf("availability state=%q, want working_directory_unavailable", got)
		}
		host.root = root
		if err := chat.InitializeWorkingDirectory(context.Background(), root); err != nil {
			t.Fatalf("initialize working directory: %v", err)
		}
		status := chat.Snapshot().FilesystemReadAvailability
		if status.State != "available" || !status.Available {
			t.Fatalf("availability after selected root=%+v", status)
		}
	})
}

func TestCapabilityAvailabilityExplainsRealProviderRoutes(t *testing.T) {
	for _, test := range []struct {
		name       string
		auth       provider.AuthMethod
		plug       provider.Provider
		modelID    string
		wantState  string
		wantReason string
	}{
		{"OpenAI API key", provider.AuthAPIKey, openai.Plugin{}, "fixture-model", "available", "authorization and approval"},
		{"OpenAI ChatGPT OAuth route", provider.AuthOAuth, openai.Plugin{}, "gpt-6-astra", "available", "authorization and approval"},
		{"OpenAI ChatGPT OAuth tested model", provider.AuthOAuth, openai.Plugin{}, "gpt-6-sol", "available", "authorization and approval"},
		{"Anthropic API key", provider.AuthAPIKey, anthropic.Plugin{}, "fixture-model", "available", "authorization and approval"},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry, err := model.NewRegistry(test.plug)
			if err != nil {
				t.Fatal(err)
			}
			config := BundledConversationToolRuntimeConfig(ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return permissions.ApprovalOnce, "", nil
			}), ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
				return ClarificationResponse{}, nil
			}))
			chat := NewChatWithToolRuntime(registry, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
			defer chat.Close()
			chat.mu.Lock()
			chat.selected = &model.Model{Provider: test.plug.ID(), AuthMethod: test.auth, ID: test.modelID}
			chat.mu.Unlock()
			snapshot := chat.Snapshot()
			for name, got := range map[string]CapabilityAvailability{"update_plan": snapshot.UpdatePlanAvailability, "request_user_input": snapshot.RequestInputAvailability} {
				if got.State != test.wantState || !strings.Contains(got.Reason, test.wantReason) {
					t.Errorf("%s availability=%+v; want state %q and reason containing %q", name, got, test.wantState, test.wantReason)
				}
			}
			definitions := chat.toolRuntime.definitions(test.plug, test.auth, test.modelID)
			if test.wantState == "available" && len(definitions) != 2 {
				t.Fatalf("verified route registered %d tools; want plan and input", len(definitions))
			}
			if test.wantState != "available" && len(definitions) != 0 {
				t.Fatalf("unverified route advertised tools: %+v", definitions)
			}
			if test.auth == provider.AuthOAuth && test.modelID == "gpt-6-sol" && snapshot.FilesystemReadAvailability.State != "backend_unavailable" {
				t.Fatalf("read capability should remain conditional on the trusted host backend: %+v", snapshot.FilesystemReadAvailability)
			}
		})
	}
}

type unsupportedPublicationProvider struct{ *publicationProvider }

func (*unsupportedPublicationProvider) RouteCapabilities(provider.AuthMethod) provider.RouteCapabilities {
	return provider.RouteCapabilities{ClientTools: provider.SupportUnsupported}
}

func newAvailabilityChat(t *testing.T, plug provider.Provider, host FilesystemReadCompositionHost) *Chat {
	t.Helper()
	providers, err := model.NewRegistry(plug)
	if err != nil {
		t.Fatal(err)
	}
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	})
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, nil
	})
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
	if config.RootHost == nil {
		config.RootHost = host
	}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "availability-profile", string(plug.ID()), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	discovery := chat.Discover(context.Background())
	if len(discovery.Models) == 0 {
		t.Fatalf("discovered models=%+v", discovery.Models)
	}
	if err := chat.Select(context.Background(), discovery.Models[0].Key(), false); err != nil {
		t.Fatal(err)
	}
	return chat
}

func TestFilesystemReadCatalogRequiresCompleteInspectedHost(t *testing.T) {
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	})
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, nil
	})
	host := &publicationHost{root: t.TempDir()}
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
	if config.Registry == nil || len(config.Registry.Definitions()) != 3 {
		t.Fatalf("complete inspected host registry=%+v", config.Registry)
	}
	definitions := config.Registry.Definitions()
	if definitions[0].ID != tools.ReadFileID {
		t.Fatalf("definitions=%+v; read_file should be sorted into the catalog", definitions)
	}
	toolRuntime := newToolRuntime(config)
	providerRoute := &toolLoopProvider{}
	if got := toolRuntime.definitions(providerRoute, provider.AuthAPIKey, "fixture-model"); len(got) != 3 {
		t.Fatalf("supported API-key route definitions=%+v", got)
	}
	if got := toolRuntime.definitions(providerRoute, provider.AuthOAuth, "fixture-model"); len(got) != 0 {
		t.Fatalf("unknown OAuth route exposed read tool: %+v", got)
	}

	unsupported := &unavailablePublicationHost{publicationHost: host}
	config = BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, unsupported)
	if config.Registry == nil || len(config.Registry.Definitions()) != 2 {
		t.Fatalf("unavailable backend retained read_file: %+v", config.Registry)
	}
}

func TestDirectoryListingCatalogRequiresExplicitHostEvidenceGate(t *testing.T) {
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	})
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, nil
	})
	base := &publicationHost{root: t.TempDir()}
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, base)
	for _, definition := range config.Registry.Definitions() {
		if definition.ID == tools.ListFilesID {
			t.Fatal("listing was advertised without the host's native-evidence gate")
		}
	}
	config = BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, &listingPublicationHost{publicationHost: base})
	found := false
	for _, definition := range config.Registry.Definitions() {
		if definition.ID == tools.ListFilesID {
			found = true
		}
	}
	if !found {
		t.Fatal("listing was not registered after trusted host evidence gate")
	}
}

func TestAdvancedListingOptionsAreNotAdvertisedOrAcceptedBeforeNativeEvidence(t *testing.T) {
	base := listFilesTool{}
	if strings.Contains(string(base.Definition().InputSchema), "recursive") {
		t.Fatal("recursive option was advertised without evidence")
	}
	if err := base.ValidateArguments(json.RawMessage(`{"path":"/tmp/sample","recursive":true}`)); err == nil {
		t.Fatal("recursive option accepted without evidence")
	}
	verified := listFilesTool{optionsAvailable: true}
	if !strings.Contains(string(verified.Definition().InputSchema), "recursive") {
		t.Fatal("recursive option was not exposed to a test composition with reviewed evidence")
	}
	if err := verified.ValidateArguments(json.RawMessage(`{"path":"/tmp/sample","recursive":true,"name_globs":["*.go"]}`)); err != nil {
		t.Fatalf("valid advanced listing request rejected: %v", err)
	}
}

func TestOversizedListingOptionsAreRejectedBeforeAdmissionOrApproval(t *testing.T) {
	globs := make([]string, 26)
	for i := range globs {
		globs[i] = strings.Repeat("a", 80) + "*"
	}
	arguments, err := json.Marshal(tools.ListFilesInput{Path: "/tmp/sample", NameGlobs: globs})
	if err != nil {
		t.Fatal(err)
	}
	optionsFrame, err := json.Marshal(struct {
		Recursive      bool
		IncludeHidden  bool
		IncludeIgnored bool
		NameGlobs      []string
	}{NameGlobs: globs})
	if err != nil || len(optionsFrame) <= 2048 {
		t.Fatalf("fixture options frame length=%d err=%v; want over 2048", len(optionsFrame), err)
	}

	registry := tools.NewRegistry()
	if err := registry.Register(listFilesTool{optionsAvailable: true}); err != nil {
		t.Fatal(err)
	}
	host := &retainedAdmissionFixture{}
	approvalCalls := 0
	readRuntime := newToolRuntime(ToolRuntimeConfig{
		Registry: registry, ReadAdmission: host,
		Approval: ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
			approvalCalls++
			return permissions.ApprovalOnce, "", nil
		}),
	})
	call := provider.ToolCall{CallID: "oversized-list", ToolID: tools.ListFilesID, Arguments: arguments}
	_, activity, _, interrupted, capture := readRuntime.executeOne(
		context.Background(), "conversation", "turn", call, registry.Definitions(), 1024,
		"/tmp", func() bool { return true }, nil, "openai/model/profile",
	)
	if activity.Outcome != tools.OutcomeNotExecuted || interrupted || capture != nil {
		t.Fatalf("oversized invocation result=%+v interrupted=%t capture=%v", activity, interrupted, capture)
	}
	if host.admitted != 0 || host.prepared != 0 || approvalCalls != 0 {
		t.Fatalf("oversized request crossed authority boundary: admitted=%d prepared=%d approvals=%d", host.admitted, host.prepared, approvalCalls)
	}
}

func TestReadFileAdvertisementRequiresSelectedRootAndApprovalIsExplicit(t *testing.T) {
	for _, test := range []struct {
		name          string
		choice        permissions.ApprovalChoice
		wantProvider  int
		wantOutcome   tools.Outcome
		wantReadCount int
	}{
		{name: "without root", choice: permissions.ApprovalOnce, wantProvider: 1, wantOutcome: tools.OutcomeNotExecuted},
		{name: "denied", choice: permissions.ApprovalDeny, wantProvider: 2, wantOutcome: tools.OutcomeDeclined},
		{name: "cancelled", choice: permissions.ApprovalCancel, wantProvider: 1, wantOutcome: tools.OutcomeCancelled},
	} {
		t.Run(test.name, func(t *testing.T) {
			fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
			providers, err := model.NewRegistry(fp)
			if err != nil {
				t.Fatal(err)
			}
			host := &publicationHost{content: []byte("synthetic fixture"), root: filepath.Dir(fp.target), target: fp.target}
			approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				return test.choice, "", nil
			})
			chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, publicationReadRuntimeConfig(approval, host))
			t.Cleanup(chat.Close)
			if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
				t.Fatal(err)
			}
			selectFirst(t, chat)
			if test.name != "without root" {
				selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
			}
			turn, _ := chat.Send(context.Background(), "read the fixture", nil)
			if test.name != "without root" && (len(turn.ToolActivities) == 0 || turn.ToolActivities[0].Outcome != test.wantOutcome) {
				t.Fatalf("activity=%+v want outcome %s", turn.ToolActivities, test.wantOutcome)
			}
			if test.name == "denied" && !strings.Contains(turn.ToolActivities[0].Message, "refused") {
				t.Fatalf("explicit denial was not described as a refusal: %+v", turn.ToolActivities[0])
			}
			requests := fp.captured()
			if len(requests) != test.wantProvider {
				t.Fatalf("provider requests=%d want=%d", len(requests), test.wantProvider)
			}
			_, advertised := definitionByID(requests[0].Tools, tools.ReadFileID)
			if advertised != (test.name != "without root") {
				t.Fatalf("read_file advertised=%t in first request tools=%+v", advertised, requests[0].Tools)
			}
			host.mu.Lock()
			reads := host.reads
			host.mu.Unlock()
			if reads != test.wantReadCount {
				t.Fatalf("read executions=%d want=%d", reads, test.wantReadCount)
			}
		})
	}
}

func TestReadFileApprovalRedirectReachesProviderWithoutReading(t *testing.T) {
	const instruction = "Please summarize the request without opening a file."
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte("must-not-be-read"), root: filepath.Dir(fp.target), target: fp.target}
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalRedirect, instruction, nil
	})
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, publicationReadRuntimeConfig(approval, host))
	t.Cleanup(chat.Close)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	turn, err := chat.Send(context.Background(), "read this file", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("redirected turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("provider requests=%d, want original call plus replanning request", len(requests))
	}
	last := requests[1].Messages
	if len(last) == 0 || last[len(last)-1].Role != provider.RoleUser || last[len(last)-1].Text != instruction {
		t.Fatalf("redirect instruction was not appended as a user message: %#v", last)
	}
	if strings.Contains(providerMessagesText(last), "must-not-be-read") {
		t.Fatal("redirect path disclosed file content")
	}
	if len(turn.ToolActivities) == 0 || turn.ToolActivities[0].Outcome != tools.OutcomeNotExecuted {
		t.Fatalf("redirect activity does not report not-executed: %+v", turn.ToolActivities)
	}
	host.mu.Lock()
	reads := host.reads
	host.mu.Unlock()
	if reads != 0 {
		t.Fatalf("redirect executed a read %d times", reads)
	}
	revision, grants := chat.toolRuntime.grants.Snapshot(chat.conversationID)
	if revision != 0 || len(grants) != 0 || chat.toolRuntime.readAuthorityCount() != 0 {
		t.Fatalf("redirect changed permission/read authority: revision=%d grants=%d authorities=%d", revision, len(grants), chat.toolRuntime.readAuthorityCount())
	}
}

type unavailablePublicationHost struct{ *publicationHost }

func (*unavailablePublicationHost) BackendStatus() (bool, string) {
	return false, "backend unavailable"
}

type twoReadProvider struct {
	*fakeProvider
	muCalls  sync.Mutex
	calls    int
	requests []provider.ChatRequest
	root     string
}

func (p *twoReadProvider) RouteCapabilities(method provider.AuthMethod) provider.RouteCapabilities {
	if method == provider.AuthOAuth || method == provider.AuthAPIKey {
		return provider.RouteCapabilities{ClientTools: provider.SupportSupported}
	}
	return provider.RouteCapabilities{ClientTools: provider.SupportUnknown}
}

func (p *twoReadProvider) StreamChat(ctx context.Context, request provider.ChatRequest, delta func(string)) (provider.Result, error) {
	p.muCalls.Lock()
	p.calls++
	call := p.calls
	p.requests = append(p.requests, request)
	p.muCalls.Unlock()
	if call == 1 {
		mk := func(id string) provider.ToolCall {
			args, _ := json.Marshal(map[string]string{"path": filepath.Join(p.root, id+".txt")})
			return provider.ToolCall{CallID: id, ToolID: tools.ID("read_file"), Arguments: args}
		}
		calls := []provider.ToolCall{mk("read-a"), mk("read-b")}
		native := make([]json.RawMessage, 0, len(calls))
		for index, call := range calls {
			encodedArgs, _ := json.Marshal(string(call.Arguments))
			item, _ := json.Marshal(map[string]any{"type": "function_call", "id": "item-read-" + string(rune('a'+index)), "call_id": call.CallID, "name": string(call.ToolID), "arguments": json.RawMessage(encodedArgs), "status": "completed"})
			native = append(native, item)
		}
		return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionToolCalls, Text: "Reading two files.", Native: native, ToolCalls: calls}, nil
	}
	return provider.Result{RequestID: request.RequestID, ModelID: request.ModelID, Outcome: provider.OutcomeCompleted, Completion: provider.CompletionFinal, Text: "safe answer", Native: []json.RawMessage{json.RawMessage(`{"type":"message","content":"safe answer"}`)}}, nil
}

func TestStage5InvalidationWhileSiblingApprovalWaitsWithholdsWholeBatch(t *testing.T) {
	const sentinel = "must-never-publish-after-sibling-invalidation"
	root := filepath.Join(t.TempDir(), "synthetic")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	fp := &twoReadProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, root: root}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte(sentinel), root: root}
	waitingB := make(chan struct{})
	releaseB := make(chan struct{})
	var approvals atomic.Int32
	approval := ToolApprovalFunc(func(ctx context.Context, _ permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		if approvals.Add(1) == 2 {
			close(waitingB)
			select {
			case <-releaseB:
				return permissions.ApprovalOnce, "", nil
			case <-ctx.Done():
				return "", "", ctx.Err()
			}
		}
		return permissions.ApprovalOnce, "", nil
	})
	config := ToolRuntimeConfig{Registry: tools.NewRegistry(), Authorizer: &fixtureAuthorizer{}, Enforcer: ToolEnforcerFunc(func(context.Context, tools.Tool, tools.Invocation, permissions.Request) (tools.Result, error) {
		return tools.Result{}, nil
	}), Approval: approval, ReadAdmission: host, RootHost: host, Grants: permissions.NewMemoryStore()}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	registerPublicationReadTool(t, chat)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, root)
	t.Cleanup(chat.Close)
	type sendResult struct {
		turn Turn
		err  error
	}
	done := make(chan sendResult, 1)
	go func() {
		turn, err := chat.Send(context.Background(), "inspect both", nil)
		done <- sendResult{turn: turn, err: err}
	}()
	select {
	case <-waitingB:
	case <-time.After(3 * time.Second):
		t.Fatal("second approval did not wait")
	}
	if got := len(fp.requests); got != 1 || strings.Contains(providerMessagesText(fp.requests[0].Messages), sentinel) || strings.Contains(providerMessagesText(chat.history), sentinel) {
		t.Fatalf("private A data escaped while B awaited: requests=%d history=%s", got, providerMessagesText(chat.history))
	}
	if _, err := chat.ClearToolGrants(); err != nil {
		t.Fatal(err)
	}
	close(releaseB)
	var result sendResult
	select {
	case result = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("invalidated batch did not stop")
	}
	if result.err != nil || result.turn.Outcome != provider.OutcomeInterrupted {
		t.Fatalf("revoked read batch outcome=%s err=%v; want interrupted without a service error", result.turn.Outcome, result.err)
	}
	if got := len(fp.requests); got != 1 {
		t.Fatalf("stale batch dispatched provider request: %d", got)
	}
	snapshotJSON, _ := json.Marshal(chat.Snapshot().Turns)
	if strings.Contains(providerMessagesText(chat.history), sentinel) || strings.Contains(string(snapshotJSON), sentinel) {
		t.Fatal("invalidated capture entered transcript or snapshot")
	}
	host.mu.Lock()
	reads := host.reads
	host.mu.Unlock()
	if reads != 1 {
		t.Fatalf("read executions=%d", reads)
	}
	if _, err := chat.Send(context.Background(), "fresh prompt", nil); err != nil {
		t.Fatal(err)
	}
	fp.muCalls.Lock()
	lastRequest := fp.requests[len(fp.requests)-1]
	fp.muCalls.Unlock()
	if strings.Contains(providerMessagesText(lastRequest.Messages), sentinel) {
		t.Fatal("invalidated bytes resurrected in a later request")
	}
}

func TestStage5LateProviderResponseCannotReinstallRetiredContext(t *testing.T) {
	const sentinel = "late-response-sensitive-synthetic-sentinel"
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt"), blockResponse: true, responseStarted: make(chan struct{}), releaseResponse: make(chan struct{})}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte(sentinel), root: filepath.Dir(fp.target), target: fp.target}
	config := ToolRuntimeConfig{Registry: tools.NewRegistry(), Authorizer: &fixtureAuthorizer{}, Enforcer: ToolEnforcerFunc(func(context.Context, tools.Tool, tools.Invocation, permissions.Request) (tools.Result, error) {
		return tools.Result{}, nil
	}), Approval: ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	}), ReadAdmission: host, RootHost: host, Grants: permissions.NewMemoryStore()}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	registerPublicationReadTool(t, chat)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	t.Cleanup(chat.Close)
	deltas := make(chan string, 1)
	done := make(chan Turn, 1)
	go func() {
		turn, _ := chat.Send(context.Background(), "read this", func(text string) { deltas <- text })
		done <- turn
	}()
	select {
	case <-fp.responseStarted:
	case <-time.After(3 * time.Second):
		t.Fatal("fake provider did not reach held response")
	}
	if _, err := chat.ClearToolGrants(); err != nil {
		t.Fatal(err)
	}
	close(fp.releaseResponse)
	var turn Turn
	select {
	case turn = <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("late provider response did not finish")
	}
	if turn.Outcome != provider.OutcomeInterrupted || turn.Text != "" {
		t.Fatalf("late response was not suppressed: %+v", turn)
	}
	select {
	case got := <-deltas:
		t.Fatalf("late delta reached UI: %q", got)
	default:
	}
	if len(chat.history) != 0 || chat.historySensitive {
		t.Fatal("retired continuation was reinstalled")
	}
	for _, item := range chat.Snapshot().Turns {
		if item.Text != "" || strings.Contains(item.Message, sentinel) {
			t.Fatalf("retired output remained in snapshot: %+v", item)
		}
	}
	if turn.Usage.InputTokens != 4 || turn.Usage.OutputTokens != 2 || turn.Usage.Known {
		t.Fatalf("provider usage was lost or marked complete during retirement: %+v", turn.Usage)
	}
}

func TestReadIDAggregateBudgetThroughScriptedChatBatch(t *testing.T) {
	const siblingCalls = 4
	readCallID := "budget-read"
	root := filepath.Join(t.TempDir(), "aggregate-budget")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := CanonicalFilesystemRoot(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	readContents := strings.Repeat("\x01", 1)
	readBase, _, err := envelopeForToolResult(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: readContents}}, false, MaxToolResultBytes)
	if err != nil {
		t.Fatal(err)
	}
	readEnriched, _, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: readContents}}, false, MaxToolResultBytes, readCallID)
	if err != nil {
		t.Fatal(err)
	}
	idOverhead := len(readEnriched) - len(readBase)
	baseFor := func(length int) (int, error) {
		encoded, truncated, err := envelopeForToolResult(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: strings.Repeat("\x01", length)}}, false, MaxToolResultBytes)
		if truncated {
			return MaxToolResultBytes + 1, nil
		}
		return len(encoded), err
	}
	low, high := 1, 64<<10
	for low < high {
		mid := (low + high + 1) / 2
		size, err := baseFor(mid)
		if err != nil {
			t.Fatal(err)
		}
		total := (siblingCalls + 1) * size
		if total <= MaxToolResultBytesPerTurn {
			low = mid
		} else {
			high = mid - 1
		}
	}
	contentLength := low
	baseSize, err := baseFor(contentLength)
	if err != nil {
		t.Fatal(err)
	}
	if total := (siblingCalls + 1) * baseSize; total > MaxToolResultBytesPerTurn || MaxToolResultBytesPerTurn-total >= idOverhead || baseSize > MaxToolResultBytes || len(readEnriched) > MaxToolResultBytes {
		t.Fatalf("invalid aggregate budget setup: base=%d ID=%d", baseSize, idOverhead)
	}
	contents := strings.Repeat("\x01", contentLength)
	readEnriched, readEnrichedTruncated, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: contents}}, false, MaxToolResultBytes, readCallID)
	if err != nil {
		t.Fatal(err)
	}
	if readEnrichedTruncated || len(readEnriched) > MaxToolResultBytes {
		t.Fatalf("fixture enriched read is truncated or exceeds per-result cap: truncated=%v bytes=%d", readEnrichedTruncated, len(readEnriched))
	}
	target := filepath.Join(root, "budget.txt")
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: target}
	readArgs, _ := json.Marshal(map[string]string{"path": target})
	fp.toolBatch = append(fp.toolBatch, provider.ToolCall{CallID: readCallID, ToolID: tools.ReadFileID, Arguments: readArgs})
	for i := 0; i < siblingCalls; i++ {
		args, _ := json.Marshal(tools.ListFilesInput{Path: root})
		fp.toolBatch = append(fp.toolBatch, provider.ToolCall{CallID: fmt.Sprintf("budget-list-%d", i), ToolID: tools.ListFilesID, Arguments: args})
	}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	baseHost := &publicationHost{content: []byte(contents), root: root, target: target}
	host := &aggregateListingPublicationHost{listingPublicationHost: listingPublicationHost{publicationHost: baseHost}}
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	})
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	})
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, baseHost, root)
	chat.toolRuntime.filesystemEditingEnabled = true
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "read and list sibling results", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("aggregate budget turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("provider requests=%d", len(requests))
	}
	var totalBytes, siblingResults int
	var completeRead bool
	for _, message := range requests[1].Messages {
		if message.Role != provider.RoleTool || message.ToolResult == nil {
			continue
		}
		totalBytes += len(message.ToolResult.Content)
		var envelope struct {
			Content    string `json:"content"`
			Truncated  bool   `json:"truncated"`
			ReadCallID string `json:"read_call_id"`
		}
		if err := json.Unmarshal([]byte(message.ToolResult.Content), &envelope); err != nil {
			t.Fatal(err)
		}
		if message.ToolResult.CallID == readCallID {
			completeRead = envelope.Content == contents && !envelope.Truncated && envelope.ReadCallID == ""
			continue
		}
		siblingResults++
		if envelope.Content != contents || envelope.Truncated {
			t.Fatalf("later sibling %s changed/truncated: content=%d truncated=%v result=%s activities=%+v", message.ToolResult.CallID, len(envelope.Content), envelope.Truncated, message.ToolResult.Content, turn.ToolActivities)
		}
	}
	if !completeRead || siblingResults != siblingCalls || totalBytes > MaxToolResultBytesPerTurn {
		t.Fatalf("provider handoff completeRead=%v siblings=%d bytes=%d", completeRead, siblingResults, totalBytes)
	}
}

func TestPublishedReadIDConsumesBudgetForLaterRoundInSameTurn(t *testing.T) {
	const firstBatchReads = 4
	firstReceiptID := "later-round-first-3"
	laterReadID := "later-round-read"
	baseFor := func(length int) (string, error) {
		encoded, truncated, err := envelopeForToolResult(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: strings.Repeat("\x01", length)}}, false, MaxToolResultBytes)
		if truncated {
			return "", nil
		}
		return encoded, err
	}
	firstEnriched, _, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: "\x01"}}, false, MaxToolResultBytes, firstReceiptID)
	if err != nil {
		t.Fatal(err)
	}
	firstBase, _, err := envelopeForToolResult(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: "\x01"}}, false, MaxToolResultBytes)
	if err != nil {
		t.Fatal(err)
	}
	firstOverhead := len(firstEnriched) - len(firstBase)
	laterEnriched, _, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: "\x01"}}, false, MaxToolResultBytes, laterReadID)
	if err != nil {
		t.Fatal(err)
	}
	laterOverhead := len(laterEnriched) - len(firstBase)
	low, high := 1, 64<<10
	for low < high {
		candidate := (low + high + 1) / 2
		encoded, err := baseFor(candidate)
		if err != nil {
			t.Fatal(err)
		}
		if encoded != "" && (firstBatchReads+1)*len(encoded)+firstOverhead <= MaxToolResultBytesPerTurn {
			low = candidate
		} else {
			high = candidate - 1
		}
	}
	contentLength := low
	base, err := baseFor(contentLength)
	if err != nil {
		t.Fatal(err)
	}
	remaining := MaxToolResultBytesPerTurn - firstBatchReads*len(base) - firstOverhead
	if base == "" || remaining < len(base) || remaining-len(base) >= laterOverhead {
		t.Fatalf("could not construct later-round budget boundary: base=%d remaining=%d ID=%d", len(base), remaining, laterOverhead)
	}
	contents := strings.Repeat("\x01", contentLength)
	firstEnriched, firstEnrichedTruncated, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: contents}}, false, MaxToolResultBytes, firstReceiptID)
	if err != nil {
		t.Fatal(err)
	}
	laterEnriched, laterEnrichedTruncated, err := envelopeForToolResultWithReadCallID(tools.OutcomeSucceeded, []tools.Content{{Kind: tools.ContentText, Text: contents}}, false, MaxToolResultBytes, laterReadID)
	if err != nil {
		t.Fatal(err)
	}
	firstBatch := make([]provider.ToolCall, 0, firstBatchReads)
	for i := 0; i < firstBatchReads; i++ {
		callID := fmt.Sprintf("later-round-first-%d", i)
		args, _ := json.Marshal(map[string]string{"path": "placeholder"})
		firstBatch = append(firstBatch, provider.ToolCall{CallID: callID, ToolID: tools.ReadFileID, Arguments: args})
	}
	secondArgs, _ := json.Marshal(map[string]string{"path": "placeholder"})
	secondBatch := []provider.ToolCall{{CallID: laterReadID, ToolID: tools.ReadFileID, Arguments: secondArgs}}
	root := filepath.Join(t.TempDir(), "later-round-budget")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err = CanonicalFilesystemRoot(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "budget.txt")
	for i := range firstBatch {
		firstBatch[i].Arguments, _ = json.Marshal(map[string]string{"path": target})
	}
	secondBatch[0].Arguments, _ = json.Marshal(map[string]string{"path": target})
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: target, toolBatches: [][]provider.ToolCall{firstBatch, secondBatch}}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	baseHost := &publicationHost{content: []byte(contents), root: root, target: target}
	host := &aggregateListingPublicationHost{listingPublicationHost: listingPublicationHost{publicationHost: baseHost}}
	approval := ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	})
	clarification := ToolClarificationFunc(func(context.Context, ClarificationRequest) (ClarificationResponse, error) {
		return ClarificationResponse{}, errors.New("clarification is not part of this fixture")
	})
	config := BundledConversationToolRuntimeConfigWithFilesystemRead(approval, clarification, host)
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, baseHost, root)
	chat.toolRuntime.filesystemEditingEnabled = true
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "read these files in sequence", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("later-round budget turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 3 {
		t.Fatalf("provider requests=%d, want two tool rounds and a final response", len(requests))
	}
	if firstEnrichedTruncated || laterEnrichedTruncated || len(firstEnriched) > MaxToolResultBytes || len(laterEnriched) > MaxToolResultBytes || len(base) > MaxToolResultBytes {
		t.Fatalf("fixture envelopes are truncated or exceed per-result cap: first=%d/%v later=%d/%v base=%d", len(firstEnriched), firstEnrichedTruncated, len(laterEnriched), laterEnrichedTruncated, len(base))
	}
	var firstID, laterID string
	var firstFound, laterFound bool
	var aggregate int
	for _, message := range requests[2].Messages {
		if message.Role != provider.RoleTool || message.ToolResult == nil {
			continue
		}
		aggregate += len(message.ToolResult.Content)
		var result struct {
			Content    string `json:"content"`
			Truncated  bool   `json:"truncated"`
			ReadCallID string `json:"read_call_id"`
		}
		if err := json.Unmarshal([]byte(message.ToolResult.Content), &result); err != nil {
			t.Fatal(err)
		}
		if message.ToolResult.CallID == firstReceiptID {
			firstFound = true
			if result.Content != contents || result.Truncated {
				t.Fatalf("first-round read was incomplete: %+v", result)
			}
			firstID = result.ReadCallID
		}
		if message.ToolResult.CallID == laterReadID {
			laterFound = true
			if result.Content != contents || result.Truncated {
				t.Fatalf("later-round read was incomplete: %+v", result)
			}
			laterID = result.ReadCallID
		}
	}
	if !firstFound || !laterFound || firstID != firstReceiptID || laterID != "" || aggregate > MaxToolResultBytesPerTurn {
		t.Fatalf("receipt budget handoff firstFound=%v firstID=%q laterFound=%v laterID=%q aggregate=%d", firstFound, firstID, laterFound, laterID, aggregate)
	}
}

func TestStage5SiblingReadTransactionsCommitAsOneBatch(t *testing.T) {
	const sentinel = "two-read-batch-content"
	root := filepath.Join(t.TempDir(), "synthetic")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	fp := &twoReadProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, root: root}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: []byte(sentinel), root: root}
	approvalCount := 0
	config := ToolRuntimeConfig{Registry: tools.NewRegistry(), Authorizer: &fixtureAuthorizer{}, Enforcer: ToolEnforcerFunc(func(context.Context, tools.Tool, tools.Invocation, permissions.Request) (tools.Result, error) {
		return tools.Result{}, nil
	}), Approval: ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		approvalCount++
		return permissions.ApprovalOnce, "", nil
	}), ReadAdmission: host, RootHost: host, Grants: permissions.NewMemoryStore()}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	registerPublicationReadTool(t, chat)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, root)
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "read both", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("turn=%+v err=%v", turn, err)
	}
	fp.muCalls.Lock()
	requests := append([]provider.ChatRequest(nil), fp.requests...)
	calls := fp.calls
	fp.muCalls.Unlock()
	if calls != 2 || len(requests) != 2 {
		t.Fatalf("provider calls=%d requests=%d", calls, len(requests))
	}
	body := providerMessagesText(requests[1].Messages)
	if strings.Count(body, sentinel) != 2 || !strings.Contains(body, "read-a") || !strings.Contains(body, "read-b") {
		t.Fatalf("not all correlated sibling results were committed: %s", body)
	}
	host.mu.Lock()
	reads := host.reads
	host.mu.Unlock()
	if reads != 2 {
		t.Fatalf("read executions=%d", reads)
	}
	if approvalCount != 2 {
		t.Fatalf("distinct reads received %d approvals; want one explicit once approval per target", approvalCount)
	}
	for _, activity := range turn.ToolActivities {
		if strings.Contains(activity.Message, sentinel) {
			t.Fatal("raw file contents appeared in activity metadata")
		}
	}
	if chat.toolRuntime.readAuthorityCount() != 0 {
		t.Fatal("per-execution authority survived tool-loop retirement")
	}
	if len(chat.toolRuntime.readContinuations) != 1 {
		t.Fatal("committed continuation provenance missing")
	}
}

func TestStage5OversizedEncodedReadIsWithheldWithoutPartialDisclosure(t *testing.T) {
	fp := &publicationProvider{fakeProvider: &fakeProvider{id: provider.OpenAI}, target: publicationTarget(t, "notes.txt")}
	providers, err := model.NewRegistry(fp)
	if err != nil {
		t.Fatal(err)
	}
	host := &publicationHost{content: bytes.Repeat([]byte{0}, 50<<10), root: filepath.Dir(fp.target), target: fp.target}
	config := ToolRuntimeConfig{Registry: tools.NewRegistry(), Authorizer: &fixtureAuthorizer{}, Enforcer: ToolEnforcerFunc(func(context.Context, tools.Tool, tools.Invocation, permissions.Request) (tools.Result, error) {
		return tools.Result{}, nil
	}), Approval: ToolApprovalFunc(func(context.Context, permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
		return permissions.ApprovalOnce, "", nil
	}), ReadAdmission: host, RootHost: host, Grants: permissions.NewMemoryStore()}
	chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
	registerPublicationReadTool(t, chat)
	if err := chat.AddProfile(context.Background(), "profile", string(provider.OpenAI), "Fixture", "synthetic-only", nil); err != nil {
		t.Fatal(err)
	}
	selectFirst(t, chat)
	selectPublicationRoot(t, chat, host, filepath.Dir(fp.target))
	t.Cleanup(chat.Close)
	turn, err := chat.Send(context.Background(), "read an oversized encoded file", nil)
	if err != nil || turn.Outcome != provider.OutcomeCompleted {
		t.Fatalf("turn=%+v err=%v", turn, err)
	}
	requests := fp.captured()
	if len(requests) != 2 {
		t.Fatalf("requests=%d", len(requests))
	}
	body := providerMessagesText(requests[1].Messages)
	if strings.Contains(body, "\\u0000\\u0000\\u0000\\u0000") || !strings.Contains(body, "content was withheld because the provider result budget was exhausted") {
		t.Fatalf("oversized content was partially disclosed or result was not truthful: %s", body)
	}
	if len(turn.ToolActivities) == 0 || turn.ToolActivities[0].Outcome != tools.OutcomeSucceeded || !strings.Contains(turn.ToolActivities[0].Message, "withheld") {
		t.Fatalf("execution outcome/disclosure status lost: %+v", turn.ToolActivities)
	}
	if chat.historySensitive || len(chat.toolRuntime.readContinuations) != 0 {
		t.Fatal("withheld oversized content created replay authority")
	}
}

func TestProviderCopiesPublishedReadIDIntoApprovedEdit(t *testing.T) {
	const original = "original contents"
	const updated = "edited contents"
	for _, providerID := range []provider.ID{provider.OpenAI, provider.Anthropic} {
		t.Run(string(providerID), func(t *testing.T) {
			fp := &publicationProvider{fakeProvider: &fakeProvider{id: providerID}, target: publicationTarget(t, "notes.txt"), editAfterRead: true, editNewText: updated}
			providers, err := model.NewRegistry(fp)
			if err != nil {
				t.Fatal(err)
			}
			baseHost := &publicationHost{content: []byte(original), root: filepath.Dir(fp.target), target: fp.target}
			host := &editablePublicationHost{publicationHost: baseHost, target: fp.target, base: original, content: updated}
			var approvals []permissions.PendingApproval
			approval := ToolApprovalFunc(func(_ context.Context, pending permissions.PendingApproval) (permissions.ApprovalChoice, string, error) {
				approvals = append(approvals, pending)
				return permissions.ApprovalOnce, "", nil
			})
			config := publicationReadRuntimeConfig(approval, baseHost)
			config.ReadAdmission = host
			config.RootHost = host
			config.EnableFilesystemEditing = true
			if err := config.Registry.Register(createFileTool{}); err != nil {
				t.Fatal(err)
			}
			chat := NewChatWithToolRuntime(providers, auth.Store{Path: filepath.Join(t.TempDir(), "auth.json")}, nil, config)
			if err := chat.AddProfile(context.Background(), "profile", string(providerID), "Fixture", "synthetic-only", nil); err != nil {
				t.Fatal(err)
			}
			selectFirst(t, chat)
			selectPublicationRoot(t, chat, baseHost, filepath.Dir(fp.target))
			t.Cleanup(chat.Close)
			turn, err := chat.Send(context.Background(), "read and edit the file", nil)
			if err != nil || turn.Outcome != provider.OutcomeCompleted {
				t.Fatalf("turn=%+v err=%v", turn, err)
			}
			requests := fp.captured()
			if len(requests) != 3 {
				t.Fatalf("provider requests=%d, want read, edit proposal, and final response", len(requests))
			}
			if !strings.Contains(requests[0].Instructions, "copy that exact ID into apply_patch") || !strings.Contains(requests[0].Instructions, "Only the current receipt ID is usable") {
				t.Fatalf("editing route lacks receipt handoff instructions: %q", requests[0].Instructions)
			}
			if len(approvals) != 2 {
				t.Fatalf("approval requests=%d, want read approval and edit approval", len(approvals))
			}
			var deliveredID string
			for _, message := range requests[1].Messages {
				if message.Role != provider.RoleTool || message.ToolResult == nil {
					continue
				}
				var result struct {
					ReadCallID string `json:"read_call_id"`
				}
				if err := json.Unmarshal([]byte(message.ToolResult.Content), &result); err == nil {
					deliveredID = result.ReadCallID
				}
			}
			if deliveredID == "" || deliveredID != "read-1" {
				t.Fatalf("provider received read_call_id=%q", deliveredID)
			}
			editApproval := approvals[1].Request
			if editApproval.Destination == "" || editApproval.Destination != approvals[0].Request.Destination || !strings.HasPrefix(editApproval.Destination, string(providerID)+"/model-a/profile/") || len(editApproval.Requirements) != 2 || editApproval.Requirements[1].Resource == nil || editApproval.Requirements[1].Resource.Target != fp.target || !strings.Contains(editApproval.Requirements[0].Description, `- "original contents"`) || !strings.Contains(editApproval.Requirements[0].Description, `+ "edited contents"`) {
				t.Fatalf("edit approval did not show exact destination, target, and complete diff: %+v", editApproval)
			}
			if host.effects != 1 {
				t.Fatalf("approved edit effects=%d, want 1", host.effects)
			}
		})
	}
}
