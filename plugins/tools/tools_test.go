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

package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fakeTool struct{ definition Definition }

func (t fakeTool) Definition() Definition { return t.definition }
func (fakeTool) ValidateArguments(arguments json.RawMessage) error {
	var value map[string]json.RawMessage
	if json.Unmarshal(arguments, &value) != nil || value == nil {
		return errors.New("arguments must be an object")
	}
	return nil
}
func (t fakeTool) Execute(_ context.Context, invocation Invocation) Result {
	return Result{ProviderCallID: invocation.ProviderCallID, Outcome: OutcomeSucceeded}
}

func TestRegistryValidatesDefinitionsAndReturnsDetachedSortedSnapshots(t *testing.T) {
	registry := NewRegistry()
	second := fakeTool{definition: Definition{ID: "write_stdin", Description: "Poll an owned process", InputSchema: json.RawMessage(`{"type":"object"}`), MaxInput: 512}}
	first := fakeTool{definition: Definition{ID: "exec_command", Description: "Run a bounded command", InputSchema: json.RawMessage(`{"type":"object","properties":{"cmd":{"type":"string"}}}`), MaxInput: 2048}}
	if err := registry.Register(second); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(first); err != nil {
		t.Fatal(err)
	}
	definitions := registry.Definitions()
	if len(definitions) != 2 || definitions[0].ID != "exec_command" || definitions[1].ID != "write_stdin" {
		t.Fatalf("definitions=%+v", definitions)
	}
	definitions[0].InputSchema[0] = 'x'
	if got, ok := registry.Lookup("exec_command"); !ok || string(got.Definition().InputSchema) != `{"type":"object","properties":{"cmd":{"type":"string"}}}` {
		t.Fatal("definition snapshot mutated the registry")
	}
	if string(registry.Definitions()[0].InputSchema) != `{"type":"object","properties":{"cmd":{"type":"string"}}}` {
		t.Fatal("caller mutation changed the stored provider definition")
	}
	if err := registry.Register(first); !errors.Is(err, ErrDuplicateTool) {
		t.Fatalf("duplicate registration error=%v", err)
	}
}

func TestRegistryRejectsInvalidDefinition(t *testing.T) {
	for _, definition := range []Definition{
		{ID: "Exec", Description: "invalid ID", InputSchema: json.RawMessage(`{"type":"object"}`), MaxInput: 20},
		{ID: "missing_description", InputSchema: json.RawMessage(`{"type":"object"}`), MaxInput: 20},
		{ID: "bad_schema", Description: "invalid schema", InputSchema: json.RawMessage(`[]`), MaxInput: 20},
		{ID: "wrong_root", Description: "wrong schema root", InputSchema: json.RawMessage(`{"type":"string"}`), MaxInput: 20},
		{ID: "no_bound", Description: "no bound", InputSchema: json.RawMessage(`{"type":"object"}`)},
	} {
		if err := NewRegistry().Register(fakeTool{definition: definition}); err == nil {
			t.Fatalf("invalid definition accepted: %+v", definition)
		}
	}
}

func TestZeroValueRegistryCanRegister(t *testing.T) {
	var registry Registry
	tool := fakeTool{definition: Definition{ID: "read_file", Description: "Read a file", InputSchema: json.RawMessage(`{"type":"object"}`), MaxInput: 32}}
	if err := registry.Register(tool); err != nil {
		t.Fatal(err)
	}
	if len(registry.Definitions()) != 1 {
		t.Fatal("zero-value registry did not retain registration")
	}
}

func TestRegisteredExposureDoesNotImplyExecutionOrAuthorization(t *testing.T) {
	tool := fakeTool{definition: Definition{ID: "read_file", Description: "Read a file", InputSchema: json.RawMessage(`{"type":"object"}`), MaxInput: 100}}
	registry := NewRegistry()
	if err := registry.Register(tool); err != nil {
		t.Fatal(err)
	}
	if _, ok := registry.Lookup("read_file"); !ok {
		t.Fatal("registered tool not exposed")
	}
	// The contract registry intentionally has no executor, grant store, or
	// approval method. The central runtime is the only execution caller.
}

func TestConversationToolSchemasAndBounds(t *testing.T) {
	for _, definition := range []Definition{UpdatePlanDefinition(), RequestUserInputDefinition(), ReadFileDefinition(), ListFilesDefinition()} {
		if definition.MaxInput <= 0 || json.Unmarshal(definition.InputSchema, new(map[string]any)) != nil {
			t.Fatalf("invalid bundled definition: %+v", definition)
		}
	}

	plan, err := ParseUpdatePlan([]byte(`{"plan":[{"step":"inspect","status":"completed"},{"step":"implement","status":"in_progress"}]}`))
	if err != nil || len(plan.Plan) != 2 || plan.Plan[1].Status != PlanInProgress {
		t.Fatalf("valid plan parse = %+v, %v", plan, err)
	}
	for _, raw := range []string{
		`{"plan":[{"step":"one","status":"in_progress"},{"step":"two","status":"in_progress"}]}`,
		`{"plan":[{"step":"one","status":"unknown"}]}`,
		`{"plan":[],"extra":true}`,
		`{"plan":[],"plan":[]}`,
		`{"plan":[]} {}`,
		`{"plan":null}`,
	} {
		if parsed, err := ParseUpdatePlan([]byte(raw)); err == nil {
			t.Fatalf("invalid plan accepted: %s as %+v", raw, parsed)
		}
	}
	nested := `{"plan":` + strings.Repeat("[", 40) + "0" + strings.Repeat("]", 40) + `}`
	if _, err := ParseUpdatePlan([]byte(nested)); err == nil {
		t.Fatal("excessively nested tool input accepted")
	}
	if _, err := ParseUpdatePlan([]byte(`{"plan":[]}` + strings.Repeat(" ", MaxPlanInputBytes))); err == nil {
		t.Fatal("oversized plan accepted")
	}

	clarification, err := ParseRequestUserInput([]byte(`{"question":"Which format?","options":[{"label":"JSON","description":"Machine-readable"}]}`))
	if err != nil || len(clarification.Options) != 1 || clarification.Options[0].Label != "JSON" {
		t.Fatalf("valid clarification parse = %+v, %v", clarification, err)
	}
	if freeText, err := ParseRequestUserInput([]byte(`{"question":"What should I know?","options":[]}`)); err != nil || len(freeText.Options) != 0 {
		t.Fatalf("free-text-only clarification = %+v, %v", freeText, err)
	}
	read, err := ParseReadFile([]byte(`{"path":"/tmp/fixture.txt"}`))
	if err != nil || read.Path != "/tmp/fixture.txt" {
		t.Fatalf("valid read input = %+v, %v", read, err)
	}
	for _, raw := range []string{
		`{"path":""}`,
		`{"path":"/tmp/file","extra":true}`,
		`{"path":"/tmp/file","path":"/tmp/other"}`,
		`{"path":"/tmp/file"} {}`,
		`{"path":null}`,
	} {
		if parsed, err := ParseReadFile([]byte(raw)); err == nil {
			t.Fatalf("invalid read input accepted: %s as %+v", raw, parsed)
		}
	}
	if _, err := ParseReadFile([]byte(`{"path":"` + strings.Repeat("x", MaxReadFilePathBytes+1) + `"}`)); err == nil {
		t.Fatal("oversized read path accepted")
	}
	listing, err := ParseListFiles([]byte(`{"path":"src"}`))
	if err != nil || listing.Path != "src" {
		t.Fatalf("valid list input = %+v, %v", listing, err)
	}
	for _, raw := range []string{`{"path":""}`, `{"path":"src","unknown":true}`, `{"path":"src","path":"other"}`, `{"path":null}`, `{"path":"src"} {}`, `{"path":"src","name_globs":["**/*.go"]}`, `{"path":"src","name_globs":["[bad"]}`} {
		if parsed, err := ParseListFiles([]byte(raw)); err == nil {
			t.Fatalf("invalid list input accepted: %s as %+v", raw, parsed)
		}
	}
	filtered, err := ParseListFiles([]byte(`{"path":"src","recursive":true,"include_hidden":true,"include_ignored":true,"name_globs":["*.go","test[0-9].txt"]}`))
	if err != nil || !filtered.Recursive || !filtered.IncludeHidden || !filtered.IncludeIgnored || len(filtered.NameGlobs) != 2 {
		t.Fatalf("valid list filters = %+v, %v", filtered, err)
	}
	if _, err := ParseListFiles([]byte(`{"path":"src","name_globs":["x"]}` + strings.Repeat(" ", MaxListFilesInputBytes))); err == nil {
		t.Fatal("oversized list request accepted")
	}
	for _, raw := range []string{
		`{"question":" ","options":[]}`,
		`{"question":"Choose","options":[{"label":"","description":""}]}`,
		`{"question":"Choose","options":[],"default":"first"}`,
		`{"question":"Choose","question":"Again","options":[]}`,
		`{"question":"Choose","options":null}`,
	} {
		if parsed, err := ParseRequestUserInput([]byte(raw)); err == nil {
			t.Fatalf("invalid clarification accepted: %s as %+v", raw, parsed)
		}
	}
}

func TestParseListFilesRejectsOptionsThatExceedWorkerFrame(t *testing.T) {
	var accepted, rejected json.RawMessage
	acceptedBytes, rejectedBytes := 0, 0
	for count := 1; count <= MaxListFilesGlobs; count++ {
		for size := 1; size <= MaxListFilesGlobBytes; size++ {
			globs := make([]string, count)
			for i := range globs {
				globs[i] = strings.Repeat("a", size-1) + "*"
			}
			options, err := json.Marshal(struct {
				Recursive      bool
				IncludeHidden  bool
				IncludeIgnored bool
				NameGlobs      []string
			}{NameGlobs: globs})
			if err != nil {
				t.Fatal(err)
			}
			input, err := json.Marshal(ListFilesInput{Path: "/tmp/sample", NameGlobs: globs})
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case len(options) <= MaxListFilesOptionsFrameBytes && len(options) > acceptedBytes:
				accepted, acceptedBytes = input, len(options)
			case len(options) > MaxListFilesOptionsFrameBytes && (rejectedBytes == 0 || len(options) < rejectedBytes):
				rejected, rejectedBytes = input, len(options)
			}
		}
	}
	if acceptedBytes == 0 || acceptedBytes > MaxListFilesOptionsFrameBytes || rejectedBytes <= MaxListFilesOptionsFrameBytes {
		t.Fatalf("could not construct adjacent frame boundary cases: accepted=%d rejected=%d", acceptedBytes, rejectedBytes)
	}
	if _, err := ParseListFiles(accepted); err != nil {
		t.Fatalf("largest in-bound options payload (%d bytes) rejected: %v", acceptedBytes, err)
	}
	if _, err := ParseListFiles(rejected); err == nil {
		t.Fatalf("over-bound options payload (%d bytes) accepted", rejectedBytes)
	}
}

func TestParseSearchFilesUsesBoundedLiteralQueryAndExactOptions(t *testing.T) {
	search, err := ParseSearchFiles([]byte(`{"path":"src","query":"TODO: fix","recursive":true,"include_hidden":true,"include_ignored":true,"name_globs":["*.go"]}`))
	if err != nil || search.Path != "src" || search.Query != "TODO: fix" || !search.Recursive || !search.IncludeHidden || !search.IncludeIgnored || len(search.NameGlobs) != 1 {
		t.Fatalf("valid search input = %+v, %v", search, err)
	}
	for _, raw := range []string{
		`{"path":"src","query":""}`,
		`{"path":"src","query":"line\nnext"}`,
		`{"path":"src","query":"line\rnext"}`,
		`{"path":"src","query":"bad\u0000query"}`,
		`{"path":"src","query":"TODO","extra":true}`,
		`{"path":"src","query":"TODO","query":"again"}`,
		`{"path":"src","query":null}`,
		`{"path":"src","query":"TODO","name_globs":["**/*.go"]}`,
	} {
		if parsed, err := ParseSearchFiles([]byte(raw)); err == nil {
			t.Fatalf("invalid search input accepted: %s as %+v", raw, parsed)
		}
	}
	tooLong, err := json.Marshal(SearchFilesInput{Path: "src", Query: strings.Repeat("q", MaxSearchFilesQueryBytes+1)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSearchFiles(tooLong); err == nil {
		t.Fatal("query above its byte bound was accepted")
	}
	if _, err := ParseSearchFiles([]byte{'{', '"', 'q', 'u', 'e', 'r', 'y', '"', ':', '"', 0xff, '"', '}'}); err == nil {
		t.Fatal("invalid UTF-8 search request was accepted")
	}
	if _, err := ParseSearchFiles([]byte(`{"path":"src","query":"TODO"}` + strings.Repeat(" ", MaxSearchFilesInputBytes))); err == nil {
		t.Fatal("oversized search request was accepted")
	}
}

func TestSearchFilesDefinitionExplainsLiteralBoundedDisclosure(t *testing.T) {
	definition := SearchFilesDefinition()
	if definition.ID != SearchFilesID || definition.MaxInput != MaxSearchFilesInputBytes || json.Unmarshal(definition.InputSchema, new(map[string]any)) != nil {
		t.Fatalf("invalid search definition: %+v", definition)
	}
	description := strings.ToLower(definition.Description)
	for _, phrase := range []string{"literal", "case-sensitive", "ext4", "other filesystems", "before approval", "once approval", "provider/model/profile destination", "utf-8", "incomplete"} {
		if !strings.Contains(description, phrase) {
			t.Errorf("search_files description %q does not contain %q", definition.Description, phrase)
		}
	}
}

func TestParseSearchFilesRejectsExpandedWorkerOptionFrameBeforeAdmission(t *testing.T) {
	globs := make([]string, MaxListFilesGlobs)
	for index := range globs {
		globs[index] = strings.Repeat("a", MaxListFilesGlobBytes-1) + "*"
	}
	raw, err := json.Marshal(SearchFilesInput{Path: "src", Query: "needle", NameGlobs: globs})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > MaxSearchFilesInputBytes {
		t.Fatalf("fixture input unexpectedly exceeds outer limit: %d", len(raw))
	}
	if _, err := ParseSearchFiles(raw); err == nil {
		t.Fatal("search options exceeding the actual worker frame were accepted")
	}
}

func TestListFilesDefinitionLimitsDisclosureToOneDirectory(t *testing.T) {
	description := strings.ToLower(ListFilesDefinition().Description)
	for _, phrase := range []string{"one directory", "once approval", "hidden", "ignored", "symlinks", "working directory grants no listing permission"} {
		if !strings.Contains(description, phrase) {
			t.Errorf("list_files description %q does not contain %q", description, phrase)
		}
	}
}

func TestCreateFileDefinitionAndStrictArguments(t *testing.T) {
	definition := CreateFileDefinition()
	if definition.ID != CreateFileID || definition.MaxInput != MaxApplyPatchInputBytes || json.Unmarshal(definition.InputSchema, new(map[string]any)) != nil {
		t.Fatalf("invalid creation definition: %+v", definition)
	}
	valid := []byte(`{"path":"nested/new.txt","content":"hello\n"}`)
	input, err := ParseCreateFile(valid)
	if err != nil || input.Path != "nested/new.txt" || input.Content != "hello\n" {
		t.Fatalf("ParseCreateFile(valid)=(%+v,%v)", input, err)
	}
	empty, err := ParseCreateFile([]byte(`{"path":"empty.txt","content":""}`))
	if err != nil || empty.Path != "empty.txt" || empty.Content != "" {
		t.Fatalf("ParseCreateFile(explicit empty content)=(%+v,%v)", empty, err)
	}
	for _, raw := range []string{
		`{"path":"empty.txt"}`,
		`{"path":"empty.txt","content":null}`,
		`{"path":"empty.txt","content":0}`,
		`{"path":"empty.txt","content":[]}`,
	} {
		if _, err := ParseCreateFile([]byte(raw)); err == nil {
			t.Errorf("ParseCreateFile(%s) unexpectedly accepted a missing or non-string content field", raw)
		}
	}
	for _, raw := range []string{
		`{"path":"../escape","content":"x"}`,
		`{"path":"/absolute","content":"x"}`,
		`{"path":"nested//file","content":"x"}`,
		`{"path":"nested\\file","content":"x"}`,
		`{"path":"file","content":"x","scope":"/tmp"}`,
	} {
		if _, err := ParseCreateFile([]byte(raw)); err == nil {
			t.Errorf("ParseCreateFile(%s) unexpectedly succeeded", raw)
		}
	}
	if _, err := ParseCreateFile([]byte(`{"path":"file","content":"\u0000"}`)); err == nil {
		t.Fatal("NUL content unexpectedly accepted")
	}
	if _, err := ParseCreateFile([]byte(`{"path":"file","content":""` + strings.Repeat(" ", MaxCreateFileInputBytes))); err == nil {
		t.Fatal("oversized input unexpectedly accepted")
	}
	tooLarge, err := json.Marshal(CreateFileInput{Path: "file", Content: strings.Repeat("a", MaxCreateFileContentBytes+1)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseCreateFile(tooLarge); err == nil {
		t.Fatal("oversized content unexpectedly accepted")
	}
	editRaw := []byte(`{"read_call_id":"read-1","old_text":"before","new_text":"after"}`)
	parsed, err := ParseApplyPatch(editRaw)
	if err != nil || parsed.Create != nil || parsed.Edit == nil || parsed.Edit.ReadCallID != "read-1" || parsed.Edit.OldText != "before" || parsed.Edit.NewText != "after" {
		t.Fatalf("ParseApplyPatch(edit)=(%+v,%v)", parsed, err)
	}
	emptyReplacement, err := ParseApplyPatch([]byte(`{"read_call_id":"read-1","old_text":"before","new_text":""}`))
	if err != nil || emptyReplacement.Edit == nil || emptyReplacement.Edit.NewText != "" {
		t.Fatalf("explicit empty edit replacement was rejected: %+v, %v", emptyReplacement, err)
	}
	created, err := ParseApplyPatch(valid)
	if err != nil || created.Create == nil || created.Edit != nil || created.Create.Path != "nested/new.txt" {
		t.Fatalf("ParseApplyPatch(creation)=(%+v,%v)", created, err)
	}
	for _, raw := range []string{
		`{"path":"f","content":"x","read_call_id":"r","old_text":"x","new_text":"y"}`,
		`{"read_call_id":"r","old_text":"x"}`,
		`{"read_call_id":"r","old_text":"x","new_text":"y","path":"f"}`,
		`{"read_call_id":"r","old_text":"","new_text":"y"}`,
		`{"read_call_id":"r","old_text":"x","new_text":"y","extra":true}`,
		`{"read_call_id":"r","old_text":"x","new_text":null}`,
	} {
		if _, err := ParseApplyPatch([]byte(raw)); err == nil {
			t.Errorf("ParseApplyPatch(%s) unexpectedly succeeded", raw)
		}
	}
}

func TestReadFileDescriptionSeparatesResolutionContextFromReadEligibility(t *testing.T) {
	description := strings.ToLower(ReadFileDefinition().Description)
	for _, phrase := range []string{
		"relative paths are resolved against the current working directory",
		"separately approved exact targets may be outside the working directory",
		"explicit once approval",
	} {
		if !strings.Contains(description, phrase) {
			t.Errorf("read_file description %q does not contain %q", description, phrase)
		}
	}
}
