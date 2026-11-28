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
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strings"
	"unicode/utf8"
)

const (
	UpdatePlanID       ID = "update_plan"
	RequestUserInputID ID = "request_user_input"

	MaxPlanInputBytes             = 16 << 10
	MaxPlanSteps                  = 32
	MaxPlanStepRunes              = 160
	MaxPlanTextBytes              = 8 << 10
	MaxUserInputBytes             = 4 << 10
	MaxUserInputQuestion          = 500
	MaxSuggestedAnswers           = 3
	MaxSuggestedAnswerLabel       = 80
	MaxSuggestedAnswerHelp        = 160
	MaxUserInputTextBytes         = 2 << 10
	MaxReadFileInputBytes         = 4 << 10
	MaxReadFilePathBytes          = 2 << 10
	MaxListFilesInputBytes        = 4 << 10
	MaxListFilesPathBytes         = 2 << 10
	MaxListFilesOptionsFrameBytes = 2048
	MaxListFilesGlobs             = 32
	MaxListFilesGlobBytes         = 128
	MaxSearchFilesInputBytes      = 8 << 10
	MaxSearchFilesQueryBytes      = 512
	MaxSearchFilesOptionsFrame    = 2048
	MaxCreateFileContentBytes     = 64 << 10
	MaxCreateFileInputBytes       = 72 << 10
	MaxCreateFilePathBytes        = 2048
	MaxEditTextBytes              = 64 << 10
	MaxApplyPatchInputBytes       = 140 << 10
)

const ReadFileID ID = "read_file"
const ListFilesID ID = "list_files"
const SearchFilesID ID = "search_files"
const CreateFileID ID = "apply_patch"

// CreateFileInput is the bounded creation-only subset of apply_patch. The
// content field contains the complete UTF-8 bytes to create, not patch hunks.
type CreateFileInput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// EditFileInput names a previously approved read and one exact replacement.
// The target and original bytes are resolved from the host-owned read receipt.
type EditFileInput struct {
	ReadCallID string `json:"read_call_id"`
	OldText    string `json:"old_text"`
	NewText    string `json:"new_text"`
}

type ApplyPatchInput struct {
	Create *CreateFileInput
	Edit   *EditFileInput
}

var createFileSchema = json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":2048},"content":{"type":"string","maxLength":65536}},"required":["path","content"],"additionalProperties":false}`)

var editFileSchema = json.RawMessage(`{"type":"object","properties":{"read_call_id":{"type":"string","minLength":1,"maxLength":256},"old_text":{"type":"string","minLength":1,"maxLength":65536},"new_text":{"type":"string","maxLength":65536}},"required":["read_call_id","old_text","new_text"],"additionalProperties":false}`)

// CreateFileDefinition describes the strict creation-or-edit variants of
// apply_patch. Trusted runtime composition registers it only for eligible
// host and startup-scope profiles.
func CreateFileDefinition() Definition {
	return Definition{
		ID:          CreateFileID,
		Description: "Create one UTF-8 text file beneath the fixed startup directory using an existing parent, or replace one exact nonempty text occurrence in a file approved with read_file earlier in this conversation. Creation uses {path,content}; editing uses {read_call_id,old_text,new_text}, with no target path. Editing shows the complete diff and needs explicit once approval. Existing creation targets are refused; edits are in-place, limited to one eligible file with original/result at most 64 KiB, and conflicts require a fresh approved read.",
		InputSchema: json.RawMessage(`{"type":"object","anyOf":[` + string(createFileSchema) + `,` + string(editFileSchema) + `]}`),
		MaxInput:    MaxApplyPatchInputBytes,
	}
}

// ParseApplyPatch distinguishes the original creation request from a bounded
// edit request and rejects mixed or ambiguous inputs before approval.
func ParseApplyPatch(raw []byte) (ApplyPatchInput, error) {
	var fields map[string]json.RawMessage
	if !utf8.Valid(raw) || len(raw) > MaxApplyPatchInputBytes || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return ApplyPatchInput{}, errors.New("apply_patch request is invalid or oversized")
	}
	_, hasPath := fields["path"]
	_, hasContent := fields["content"]
	_, hasRead := fields["read_call_id"]
	_, hasOld := fields["old_text"]
	_, hasNew := fields["new_text"]
	if hasPath || hasContent {
		if hasRead || hasOld || hasNew {
			return ApplyPatchInput{}, errors.New("apply_patch cannot mix creation and edit fields")
		}
		create, err := ParseCreateFile(raw)
		if err != nil {
			return ApplyPatchInput{}, err
		}
		return ApplyPatchInput{Create: &create}, nil
	}
	if !hasRead || !hasOld || !hasNew || len(fields) != 3 {
		return ApplyPatchInput{}, errors.New("edit requires read_call_id, old_text, and new_text only")
	}
	var edit EditFileInput
	if err := decodeStrictObject(raw, MaxApplyPatchInputBytes, &edit); err != nil {
		return ApplyPatchInput{}, err
	}
	var replacement *string
	if err := json.Unmarshal(fields["new_text"], &replacement); err != nil || replacement == nil {
		return ApplyPatchInput{}, errors.New("edit replacement must be explicitly provided as a string")
	}
	edit.NewText = *replacement
	if edit.ReadCallID == "" || len(edit.ReadCallID) > 256 || strings.TrimSpace(edit.ReadCallID) != edit.ReadCallID ||
		len(edit.OldText) == 0 || len(edit.OldText) > MaxEditTextBytes || len(edit.NewText) > MaxEditTextBytes ||
		!utf8.ValidString(edit.OldText) || !utf8.ValidString(edit.NewText) || strings.ContainsAny(edit.OldText+edit.NewText, "\x00") {
		return ApplyPatchInput{}, errors.New("edit text or read reference is outside its supported bound")
	}
	return ApplyPatchInput{Edit: &edit}, nil
}

// ParseCreateFile strictly validates one relative target and complete frozen
// UTF-8 content. Authority and parent resolution remain host-owned.
func ParseCreateFile(raw []byte) (CreateFileInput, error) {
	var input CreateFileInput
	if !utf8.Valid(raw) {
		return CreateFileInput{}, errors.New("creation request is not valid UTF-8")
	}
	if err := decodeStrictObject(raw, MaxCreateFileInputBytes, &input); err != nil {
		return CreateFileInput{}, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return CreateFileInput{}, errors.New("creation request is not a JSON object")
	}
	contentRaw, present := fields["content"]
	var content *string
	if !present || json.Unmarshal(contentRaw, &content) != nil || content == nil {
		return CreateFileInput{}, errors.New("creation content must be explicitly provided as a string")
	}
	input.Content = *content
	if input.Path == "" || len(input.Path) > MaxCreateFilePathBytes || strings.ContainsAny(input.Path, "\\\x00") || strings.HasPrefix(input.Path, "/") {
		return CreateFileInput{}, errors.New("creation path is empty, absolute, or outside its input bound")
	}
	for _, component := range strings.Split(input.Path, "/") {
		if component == "" || component == "." || component == ".." {
			return CreateFileInput{}, errors.New("creation path contains an unsupported component")
		}
	}
	if path.Clean(input.Path) != input.Path {
		return CreateFileInput{}, errors.New("creation path is not canonical")
	}
	if !utf8.ValidString(input.Content) || strings.IndexByte(input.Content, 0) >= 0 || len(input.Content) > MaxCreateFileContentBytes {
		return CreateFileInput{}, errors.New("creation content must be NUL-free UTF-8 text no larger than 64 KiB")
	}
	return input, nil
}

type ReadFileInput struct {
	Path string `json:"path"`
}

var readFileSchema = json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":2048}},"required":["path"],"additionalProperties":false}`)

// ReadFileDefinition describes the bounded exact-file disclosure capability.
// Every invocation still requires trusted host admission and explicit once approval.
func ReadFileDefinition() Definition {
	return Definition{ID: ReadFileID, Description: "Read one exact regular file. Relative paths are resolved against the current working directory. Separately approved exact targets may be outside the working directory when host eligibility checks allow. Each read requires explicit once approval; contents are unclassified, may be sensitive, are sent to this selected provider, and may recur in this conversation. The working directory grants no read permission. No listing, writes, rename, deletion, or shell access.", InputSchema: append(json.RawMessage(nil), readFileSchema...), MaxInput: MaxReadFileInputBytes}
}

// ParseReadFile validates the strict provider input without normalizing its path.
// The trusted host applies platform-specific canonical path and scope checks.
func ParseReadFile(raw []byte) (ReadFileInput, error) {
	var input ReadFileInput
	if err := decodeStrictObject(raw, MaxReadFileInputBytes, &input); err != nil {
		return ReadFileInput{}, err
	}
	if input.Path == "" || len(input.Path) > MaxReadFilePathBytes || strings.IndexByte(input.Path, 0) >= 0 {
		return ReadFileInput{}, errors.New("read path is empty or outside its input bound")
	}
	return input, nil
}

// ListFilesInput identifies a directory and bounded discovery filters.
type ListFilesInput struct {
	Path           string   `json:"path"`
	Recursive      bool     `json:"recursive,omitempty"`
	IncludeHidden  bool     `json:"include_hidden,omitempty"`
	IncludeIgnored bool     `json:"include_ignored,omitempty"`
	NameGlobs      []string `json:"name_globs,omitempty"`
}

var listFilesSchema = json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":2048},"recursive":{"type":"boolean"},"include_hidden":{"type":"boolean"},"include_ignored":{"type":"boolean"},"name_globs":{"type":"array","items":{"type":"string","minLength":1,"maxLength":128},"maxItems":32}},"required":["path"],"additionalProperties":false}`)

// ListFilesDefinition describes the once-approved, nonrecursive name-disclosure
// request. Host composition must withhold it until directory enforcement and
// native evidence are accepted.
func ListFilesDefinition() Definition {
	return ListFilesDefinitionWithOptions(false)
}

func ListFilesDefinitionWithOptions(optionsAvailable bool) Definition {
	if !optionsAvailable {
		return Definition{ID: ListFilesID, Description: "List names in one directory only (nonrecursive). Hidden entries, ignored entries, and .git are excluded. Every request needs explicit once approval naming the directory and selected provider destination. Symlinks are not followed. Results include an incomplete flag when a bound is reached. Names and counts may be sensitive. Changing the working directory grants no listing permission. This operation does not change files; creation, where registered, uses the separate apply_patch approval.", InputSchema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":2048}},"required":["path"],"additionalProperties":false}`), MaxInput: MaxListFilesInputBytes}
	}
	return Definition{ID: ListFilesID, Description: "List names beneath one directory. Defaults are nonrecursive and exclude hidden and ignored entries. Explicitly request recursion, hidden or ignored entries, and basename glob filters; filters do not limit traversal. .git is always excluded. Every request needs explicit once approval showing the directory, all effective options, and selected provider destination. Symlinks are not followed and mount boundaries are not crossed. Results include an incomplete flag when a bound is reached. Names and counts may be sensitive. Changing the working directory grants no listing permission. This operation does not change files; creation, where registered, uses the separate apply_patch approval.", InputSchema: append(json.RawMessage(nil), listFilesSchema...), MaxInput: MaxListFilesInputBytes}
}

// ParseListFiles strictly validates the bounded discovery request.
func ParseListFiles(raw []byte) (ListFilesInput, error) {
	var input ListFilesInput
	if err := decodeStrictObject(raw, MaxListFilesInputBytes, &input); err != nil {
		return ListFilesInput{}, err
	}
	if input.Path == "" || len(input.Path) > MaxListFilesPathBytes || strings.IndexByte(input.Path, 0) >= 0 {
		return ListFilesInput{}, errors.New("listing path is empty or outside its input bound")
	}
	if len(input.NameGlobs) > MaxListFilesGlobs {
		return ListFilesInput{}, errors.New("too many filename globs")
	}
	for _, pattern := range input.NameGlobs {
		if pattern == "" || len(pattern) > MaxListFilesGlobBytes || strings.IndexByte(pattern, 0) >= 0 || strings.ContainsAny(pattern, "/\\") {
			return ListFilesInput{}, errors.New("filename glob is empty, too long, or contains a path separator")
		}
		if strings.Contains(pattern, "**") || strings.Contains(pattern, `\`) {
			return ListFilesInput{}, errors.New("filename glob uses unsupported syntax")
		}
		if _, err := path.Match(strings.ReplaceAll(pattern, "[!", "[^"), ""); err != nil {
			return ListFilesInput{}, errors.New("filename glob is invalid")
		}
	}
	encodedOptions, err := json.Marshal(struct {
		Recursive      bool
		IncludeHidden  bool
		IncludeIgnored bool
		NameGlobs      []string
	}{
		Recursive:      input.Recursive,
		IncludeHidden:  input.IncludeHidden,
		IncludeIgnored: input.IncludeIgnored,
		NameGlobs:      append([]string(nil), input.NameGlobs...),
	})
	if err != nil || len(encodedOptions) > MaxListFilesOptionsFrameBytes {
		return ListFilesInput{}, errors.New("listing options exceed the worker transfer bound")
	}
	return input, nil
}

// SearchFilesInput identifies a directory search and its approved discovery
// filters. Query matching is literal and case-sensitive, one line at a time.
type SearchFilesInput struct {
	Path           string   `json:"path"`
	Query          string   `json:"query"`
	Recursive      bool     `json:"recursive,omitempty"`
	IncludeHidden  bool     `json:"include_hidden,omitempty"`
	IncludeIgnored bool     `json:"include_ignored,omitempty"`
	NameGlobs      []string `json:"name_globs,omitempty"`
}

var searchFilesSchema = json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","minLength":1,"maxLength":2048},"query":{"type":"string","minLength":1,"maxLength":512},"recursive":{"type":"boolean"},"include_hidden":{"type":"boolean"},"include_ignored":{"type":"boolean"},"name_globs":{"type":"array","items":{"type":"string","minLength":1,"maxLength":128},"maxItems":32}},"required":["path","query"],"additionalProperties":false}`)

// SearchFilesDefinition describes the once-approved bounded literal search.
// Runtime composition withholds it until the measured worker profile is
// available; admission additionally requires an ext4 target directory.
func SearchFilesDefinition() Definition {
	return Definition{
		ID:          SearchFilesID,
		Description: "Search one approved directory on ext4 for a nonempty, case-sensitive literal query, one line at a time. Requests targeting other filesystems are refused before approval. Defaults are nonrecursive and exclude hidden and ignored entries; .git and protected resources are always excluded. Explicitly request recursion, hidden or ignored entries, and basename glob filters; filters do not limit traversal. Only UTF-8 regular files up to 64 KiB are searched. Each request needs explicit once approval showing the exact directory, literal query, all effective options, and selected provider/model/profile destination. Results are bounded and identify incomplete coverage; an incomplete search must not be treated as an exhaustive no-match result. Matching content is sensitive and may recur in this conversation. Starting in a directory or approving a listing grants no search permission. No regex or shell; creation, where registered, uses a separate apply_patch approval.",
		InputSchema: append(json.RawMessage(nil), searchFilesSchema...),
		MaxInput:    MaxSearchFilesInputBytes,
	}
}

// ParseSearchFiles strictly validates the bounded search request, including
// the exact option frame passed to the fixed worker.
func ParseSearchFiles(raw []byte) (SearchFilesInput, error) {
	var input SearchFilesInput
	if !utf8.Valid(raw) {
		return SearchFilesInput{}, errors.New("search request is not valid UTF-8")
	}
	if err := decodeStrictObject(raw, MaxSearchFilesInputBytes, &input); err != nil {
		return SearchFilesInput{}, err
	}
	if input.Path == "" || len(input.Path) > MaxListFilesPathBytes || strings.IndexByte(input.Path, 0) >= 0 {
		return SearchFilesInput{}, errors.New("search path is empty or outside its input bound")
	}
	if input.Query == "" || len(input.Query) > MaxSearchFilesQueryBytes || strings.ContainsAny(input.Query, "\r\n\x00") {
		return SearchFilesInput{}, errors.New("search query is empty or outside its input bound")
	}
	if len(input.NameGlobs) > MaxListFilesGlobs {
		return SearchFilesInput{}, errors.New("too many filename globs")
	}
	for _, pattern := range input.NameGlobs {
		if pattern == "" || len(pattern) > MaxListFilesGlobBytes || strings.ContainsAny(pattern, "/\\\x00") || strings.Contains(pattern, "**") || strings.Contains(pattern, `\\`) {
			return SearchFilesInput{}, errors.New("filename glob is empty, too long, or contains unsupported syntax")
		}
		if _, err := path.Match(strings.ReplaceAll(pattern, "[!", "[^"), ""); err != nil {
			return SearchFilesInput{}, errors.New("filename glob is invalid")
		}
	}
	frame, err := json.Marshal(struct {
		Query          string   `json:"query"`
		Recursive      bool     `json:"recursive"`
		IncludeHidden  bool     `json:"include_hidden"`
		IncludeIgnored bool     `json:"include_ignored"`
		NameGlobs      []string `json:"name_globs"`
	}{input.Query, input.Recursive, input.IncludeHidden, input.IncludeIgnored, append([]string{}, input.NameGlobs...)})
	if err != nil || len(frame) > MaxSearchFilesOptionsFrame {
		return SearchFilesInput{}, errors.New("search options exceed the worker transfer bound")
	}
	input.NameGlobs = append([]string(nil), input.NameGlobs...)
	return input, nil
}

// PlanStatus is a status in the current conversation's replaceable plan.
type PlanStatus string

const (
	PlanPending    PlanStatus = "pending"
	PlanInProgress PlanStatus = "in_progress"
	PlanCompleted  PlanStatus = "completed"
)

// PlanStep is one bounded, in-memory plan item.
type PlanStep struct {
	Step   string     `json:"step"`
	Status PlanStatus `json:"status"`
}

// UpdatePlanInput replaces the complete plan. A valid update replaces all
// prior steps atomically; omitted steps are removed.
type UpdatePlanInput struct {
	Plan []PlanStep `json:"plan"`
}

// SuggestedAnswer is an optional suggestion shown alongside free text entry.
type SuggestedAnswer struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

// RequestUserInputInput describes one concise clarification interaction.
// Options are suggestions only; an empty list still permits a free-text answer.
type RequestUserInputInput struct {
	Question string            `json:"question"`
	Options  []SuggestedAnswer `json:"options"`
}

var updatePlanSchema = json.RawMessage(`{"type":"object","properties":{"plan":{"type":"array","maxItems":32,"items":{"type":"object","properties":{"step":{"type":"string","maxLength":160},"status":{"type":"string","enum":["pending","in_progress","completed"]}},"required":["step","status"],"additionalProperties":false}}},"required":["plan"],"additionalProperties":false}`)

var requestUserInputSchema = json.RawMessage(`{"type":"object","properties":{"question":{"type":"string","maxLength":500},"options":{"type":"array","maxItems":3,"items":{"type":"object","properties":{"label":{"type":"string","maxLength":80},"description":{"type":"string","maxLength":160}},"required":["label","description"],"additionalProperties":false}}},"required":["question","options"],"additionalProperties":false}`)

// UpdatePlanDefinition is a detached provider-facing strict JSON schema.
func UpdatePlanDefinition() Definition {
	return Definition{ID: UpdatePlanID, Description: "Atomically replace the complete in-memory plan for this conversation. Use pending, in_progress, or completed statuses; an empty plan clears it. This creates no permissions or persistent task.", InputSchema: append(json.RawMessage(nil), updatePlanSchema...), MaxInput: MaxPlanInputBytes}
}

// RequestUserInputDefinition is a detached provider-facing strict JSON schema.
func RequestUserInputDefinition() Definition {
	return Definition{ID: RequestUserInputID, Description: "Ask the user one concise clarification. Suggested answers are optional; the user must explicitly choose one, submit free text, or decline. Submitted answers are returned to the selected model; cancellation stops the turn.", InputSchema: append(json.RawMessage(nil), requestUserInputSchema...), MaxInput: MaxUserInputBytes}
}

// ParseUpdatePlan validates a complete bounded replacement before any caller
// mutates conversation state.
func ParseUpdatePlan(raw []byte) (UpdatePlanInput, error) {
	var input UpdatePlanInput
	if err := decodeStrictObject(raw, MaxPlanInputBytes, &input); err != nil {
		return UpdatePlanInput{}, err
	}
	if err := ValidatePlanSteps(input.Plan); err != nil {
		return UpdatePlanInput{}, err
	}
	input.Plan = append(make([]PlanStep, 0, len(input.Plan)), input.Plan...)
	return input, nil
}

// ValidatePlanSteps validates the semantic bounds shared by provider input and
// the in-memory conversation plan store. It does not apply the provider wire
// encoding limit to already-decoded values.
func ValidatePlanSteps(plan []PlanStep) error {
	if plan == nil || len(plan) > MaxPlanSteps {
		return errors.New("plan must contain at most 32 steps")
	}
	inProgress := 0
	textBytes := 0
	for _, step := range plan {
		if !validBoundedText(step.Step, MaxPlanStepRunes) || strings.TrimSpace(step.Step) == "" {
			return errors.New("plan step text is invalid")
		}
		textBytes += len(step.Step)
		switch step.Status {
		case PlanPending, PlanCompleted:
		case PlanInProgress:
			inProgress++
		default:
			return errors.New("plan step status is invalid")
		}
	}
	if inProgress > 1 || textBytes > MaxPlanTextBytes {
		return errors.New("plan exceeds its status or text bound")
	}
	return nil
}

// ParseRequestUserInput validates a bounded clarification request. Suggested
// answers never become an answer unless the user explicitly chooses one.
func ParseRequestUserInput(raw []byte) (RequestUserInputInput, error) {
	var input RequestUserInputInput
	if err := decodeStrictObject(raw, MaxUserInputBytes, &input); err != nil {
		return RequestUserInputInput{}, err
	}
	if !validBoundedText(input.Question, MaxUserInputQuestion) || strings.TrimSpace(input.Question) == "" || input.Options == nil || len(input.Options) > MaxSuggestedAnswers {
		return RequestUserInputInput{}, errors.New("clarification question or suggestions are invalid")
	}
	textBytes := len(input.Question)
	for _, option := range input.Options {
		if !validBoundedText(option.Label, MaxSuggestedAnswerLabel) || strings.TrimSpace(option.Label) == "" || !validBoundedText(option.Description, MaxSuggestedAnswerHelp) {
			return RequestUserInputInput{}, errors.New("clarification suggestion is invalid")
		}
		textBytes += len(option.Label) + len(option.Description)
	}
	if textBytes > MaxUserInputTextBytes {
		return RequestUserInputInput{}, errors.New("clarification text exceeds its bound")
	}
	input.Options = append([]SuggestedAnswer(nil), input.Options...)
	return input, nil
}

func validBoundedText(value string, maxRunes int) bool {
	return utf8.ValidString(value) && len([]rune(value)) <= maxRunes
}

func decodeStrictObject(raw []byte, maxBytes int, target any) error {
	if len(raw) == 0 || len(raw) > maxBytes || !utf8.Valid(raw) {
		return errors.New("tool input is empty, invalid, or oversized")
	}
	duplicateCheck := json.NewDecoder(bytes.NewReader(raw))
	if err := checkJSONValue(duplicateCheck, 0); err != nil {
		return errors.New("tool input is not a strict JSON value")
	}
	if _, err := duplicateCheck.Token(); err != io.EOF {
		return errors.New("tool input has trailing data")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("tool input does not match its schema")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("tool input has trailing data")
	}
	return nil
}

func checkJSONValue(decoder *json.Decoder, depth int) error {
	if depth > 32 {
		return errors.New("JSON nesting exceeds its bound")
	}
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, compound := token.(json.Delim)
	if !compound {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("object key is not a string")
			}
			if _, duplicate := seen[key]; duplicate {
				return errors.New("duplicate object key")
			}
			seen[key] = struct{}{}
			if err := checkJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim('}') {
			return errors.New("object is malformed")
		}
	case '[':
		for decoder.More() {
			if err := checkJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		end, err := decoder.Token()
		if err != nil || end != json.Delim(']') {
			return errors.New("array is malformed")
		}
	default:
		return errors.New("JSON delimiter is invalid")
	}
	return nil
}
