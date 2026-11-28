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

// Package tview provides the initial experimental terminal UI. It owns input,
// filtering, focus, rendering, and scroll state; chat semantics stay in Client.
package tview

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	modelprovider "github.com/ayeshLK/komposyn/plugins/model-provider"
	"github.com/ayeshLK/komposyn/plugins/ui"
	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	tv "github.com/rivo/tview"
)

type Plugin struct {
	screen    tcell.Screen
	clipboard clipboardWriter
}

func (Plugin) ID() string          { return "tview" }
func (Plugin) DisplayName() string { return "tview" }
func New() Plugin                  { return Plugin{} }

type entry struct {
	label  string
	action string
	model  *ui.Model
}

type command struct{ name, description, action string }

type outputPart struct {
	text       string
	assistant  bool
	message    bool
	activityID string
	turnID     string
}

type transcriptView struct {
	*tv.TextArea
	onNavigation func(*tcell.EventKey)
}

func newTranscriptView() *transcriptView {
	area := tv.NewTextArea().SetWrap(true).SetWordWrap(false).SetTextStyle(tcell.StyleDefault.Foreground(tcell.ColorDefault).Background(tcell.ColorDefault))
	area.SetBackgroundColor(tcell.ColorDefault)
	return &transcriptView{TextArea: area}
}

func (v *transcriptView) GetText(_ bool) string { return v.TextArea.GetText() }
func (v *transcriptView) Clear() *transcriptView {
	v.TextArea.SetText("", false)
	return v
}
func (v *transcriptView) ScrollToBeginning() *transcriptView {
	v.TextArea.SetOffset(0, 0)
	return v
}

// composerInput adapts tview's multiline editor to the composer API.
type composerInput struct{ *tv.TextArea }

func newComposerInput() *composerInput {
	return &composerInput{TextArea: tv.NewTextArea().SetLabel("> ").SetWrap(true).SetWordWrap(true)}
}

func (i *composerInput) SetText(text string) *composerInput {
	i.TextArea.SetText(text, true)
	return i
}

func (i *composerInput) SetChangedFunc(handler func(string)) *composerInput {
	i.TextArea.SetChangedFunc(func() { handler(i.GetText()) })
	return i
}

const usageWideThreshold = 100
const compactHeaderWidth = 100
const compactHeaderRows = 4
const expandedHeaderRows = 5

type credentialOperation struct {
	ctx     context.Context
	cancel  context.CancelFunc
	loginID string
}

type terminal struct {
	app                          *tv.Application
	done                         chan struct{}
	client                       ui.Client
	ctx                          context.Context
	cancel                       context.CancelFunc
	wg                           sync.WaitGroup
	lifecycleMu                  sync.Mutex
	screenMu                     sync.RWMutex
	stopping                     bool
	stopOnce                     sync.Once
	closing                      atomic.Bool
	runReturned                  atomic.Bool
	output                       *transcriptView
	transcript                   []outputPart
	screen                       tcell.Screen
	latestCompletedReply         string
	clipboard                    *clipboardQueue
	followingTranscript          bool
	transcriptScrollRow          int
	transcriptNeedsScroll        bool
	lastScreenWidth              int
	lastScreenHeight             int
	selectionDragging            atomic.Bool
	chatRootActive               atomic.Bool
	selectionMoved               atomic.Bool
	selectionMouseY              atomic.Int32
	selectionDownY               int
	selectionDownX               int
	selectionClickTime           time.Time
	selectionClickX              int
	selectionClickY              int
	selectionClickCount          int
	selectionSnapshot            bool
	selectionNeedsRestore        bool
	selectionSnapshotFrom        int
	selectionSnapshotTo          int
	mouseEnabled                 bool
	header                       *tv.TextView
	input                        *composerInput
	promptHistory                []string
	promptHistoryIndex           int
	promptHistoryDraft           string
	browsingPrompts              bool
	layout                       *tv.Flex
	body                         *tv.Flex
	usagePane                    *tv.TextView
	footer                       *tv.TextView
	composer                     *tv.Flex
	commandList                  *tv.List
	usageCompact                 *tv.TextView
	commands                     []command
	commandItems                 []command
	usageVisible                 bool
	wide                         bool
	layoutReady                  bool
	compactUsageShown            bool
	usageCursor                  int
	terminalWidth                int
	pickerQuery                  string
	picker                       *tv.List
	modelList                    *tv.List
	pickerInput                  *tv.InputField
	pickerStatus                 *tv.TextView
	pickerLayout                 *tv.Flex
	entries                      []entry
	modelEntries                 []entry
	discovery                    ui.Discovery
	credentialOp                 *credentialOperation
	approvalRequest              *ui.ApprovalRequest
	approvalGuard                atomic.Bool
	approvalDismissed            map[string]struct{}
	approvalRedirectVisible      bool
	approvalRedirectDraftID      string
	approvalRedirectDraft        string
	clarificationRequest         *ui.ClarificationRequest
	clarificationGuard           atomic.Bool
	clarificationStatus          *tv.TextView
	clarificationAnswer          *composerInput
	clarificationDraftID         string
	clarificationDraft           string
	permissionGrants             []ui.ToolGrant
	activitySeen                 map[string]bool
	permissionsFromApproval      bool
	permissionsFromClarification bool
	permissionsVisible           bool
	permissionsLoadGeneration    uint64
	planPane                     *tv.TextView
	planSnapshot                 string
}

func (u *terminal) beginCredentialOperation() *credentialOperation {
	u.cancelCredentialOperation(u.credentialOp)
	ctx, cancel := context.WithCancel(u.ctx)
	op := &credentialOperation{ctx: ctx, cancel: cancel}
	u.credentialOp = op
	return op
}

func (u *terminal) cancelCredentialOperation(op *credentialOperation) {
	if op == nil {
		return
	}
	if u.credentialOp == op {
		u.credentialOp = nil
	}
	op.cancel()
	if op.loginID != "" {
		u.client.CancelLogin(op.loginID)
	}
}

func (p Plugin) Run(parent context.Context, client ui.Client) error {
	ctx, cancel := context.WithCancel(parent)
	u := &terminal{app: tv.NewApplication(), client: client, ctx: ctx, cancel: cancel, usageVisible: true, mouseEnabled: true, followingTranscript: true}
	u.output = newTranscriptView()
	u.output.onNavigation = u.updateTranscriptScrollAfterKeyboard
	u.output.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight, tcell.KeyHome, tcell.KeyEnd, tcell.KeyPgUp, tcell.KeyPgDn:
			return event
		default:
			return nil
		}
	})
	u.usagePane = tv.NewTextView().SetScrollable(true)
	u.usagePane.SetBorder(true).SetTitle(" Usage · this run ")
	u.body = tv.NewFlex().SetDirection(tv.FlexColumn).AddItem(u.output, 0, 1, false).AddItem(u.usagePane, 0, 0, false)
	u.header = tv.NewTextView().SetDynamicColors(true).SetTextAlign(tv.AlignLeft)
	u.planPane = tv.NewTextView().SetScrollable(true).SetDynamicColors(false)
	u.planPane.SetBorder(true).SetTitle(" Plan · this conversation only ")
	u.footer = tv.NewTextView().SetText("/copy reply · /copy all · drag/double/triple select · Ctrl+T terminal select · ↑/↓ history · Tab focus · Ctrl+U usage · Ctrl+N/P models · PgUp/Dn scroll · Ctrl+L clear · Ctrl+C cancel")
	u.commandList = tv.NewList().ShowSecondaryText(false)
	u.usageCompact = tv.NewTextView().SetScrollable(true)
	u.commands = supportedCommands()
	u.input = newComposerInput().SetChangedFunc(func(text string) { u.refreshCommandSuggestions(text) })
	u.composer = tv.NewFlex().SetDirection(tv.FlexRow).AddItem(u.commandList, 0, 0, false).AddItem(u.usageCompact, 0, 0, false).AddItem(u.input, 4, 0, true)
	u.layout = tv.NewFlex().SetDirection(tv.FlexRow).AddItem(u.header, expandedHeaderRows, 0, false).AddItem(u.planPane, 0, 0, false).AddItem(u.body, 0, 1, false).AddItem(u.composer, 0, 1, true).AddItem(u.footer, 1, 0, false)
	u.layout.SetBorder(true).SetTitle(" KompoSyn · Temporary Chat ")
	u.updateBanner()
	u.updateUsage()
	u.updatePlanDisplay(client.Snapshot().Plan)
	u.app.SetBeforeDrawFunc(func(screen tcell.Screen) bool {
		u.captureSelectionSnapshot()
		u.screenMu.Lock()
		u.screen = screen
		u.screenMu.Unlock()
		width, height := screen.Size()
		if width != u.lastScreenWidth || height != u.lastScreenHeight {
			u.lastScreenWidth, u.lastScreenHeight = width, height
			if u.followingTranscript {
				u.transcriptNeedsScroll = true
			}
		}
		u.setTerminalWidth(width)
		return false
	})
	u.app.EnablePaste(true)
	u.app.SetMouseCapture(u.captureTranscriptMouse)
	u.clipboard = newClipboardQueue(ctx, p.clipboard, func(text string) {
		u.screenMu.RLock()
		screen := u.screen
		if screen != nil {
			screen.SetClipboard([]byte(text))
		}
		u.screenMu.RUnlock()
	}, u.writeAsync)
	u.input.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			if u.suggestionsActive() && !strings.ContainsAny(u.input.GetText(), "\r\n") {
				u.selectCommandSuggestion()
			} else {
				u.dismissCommandSuggestions()
				u.submit()
			}
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			u.dismissCommandSuggestions()
			return nil
		}
		if u.suggestionsActive() {
			switch event.Key() {
			case tcell.KeyUp:
				u.moveCommandSuggestion(-1)
				return nil
			case tcell.KeyDown:
				u.moveCommandSuggestion(1)
				return nil
			case tcell.KeyTab:
				u.completeCommandSuggestion()
				return nil
			case tcell.KeyEscape:
				u.dismissCommandSuggestions()
				return nil
			}
		}
		switch event.Key() {
		case tcell.KeyUp:
			if !u.browsingPrompts && strings.ContainsAny(u.input.GetText(), "\r\n") {
				return event
			}
			u.recallPrompt(-1)
			return nil
		case tcell.KeyDown:
			if !u.browsingPrompts && strings.ContainsAny(u.input.GetText(), "\r\n") {
				return event
			}
			u.recallPrompt(1)
			return nil
		}
		return event
	})
	u.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if u.approvalRequest != nil {
			if event.Key() == tcell.KeyEscape {
				if u.permissionsVisible {
					u.returnPermissionView()
					return nil
				}
				if u.approvalRedirectVisible {
					u.returnToApproval(u.approvalRedirectDraftID)
					return nil
				}
				u.answerApproval(ui.ApprovalCancel, "")
				return nil
			}
			if u.approvalGuard.Swap(false) {
				return nil
			}
			return event
		}
		if u.clarificationRequest != nil {
			if event.Key() == tcell.KeyEscape {
				if u.permissionsVisible {
					u.returnPermissionView()
				} else {
					u.answerClarification(ui.ClarificationCancel, "")
				}
				return nil
			}
			if u.clarificationGuard.Load() {
				// Ignore only a potentially stale acceptance key while focus is
				// outside the answer editor. Ordinary input and cancellation must
				// work immediately after the clarification appears.
				focus := u.app.GetFocus()
				accept := event.Key() == tcell.KeyEnter || (event.Key() == tcell.KeyRune && event.Rune() == ' ')
				u.clarificationGuard.Store(false)
				if accept && focus != u.clarificationAnswer {
					return nil
				}
			}
			if event.Key() == tcell.KeyCtrlC {
				u.client.Cancel()
				u.write("\nCancelling the active request…\n")
				return nil
			}
			return event
		}
		if event.Key() == tcell.KeyCtrlC {
			if u.transcriptFocused() && u.output.HasSelection() {
				u.copySelection()
				return nil
			}
			if u.client.Snapshot().Active {
				u.client.Cancel()
				u.write("\nCancelling the active request…\n")
			} else {
				u.stop()
			}
			return nil
		}
		if event.Key() == tcell.KeyEscape && u.transcriptFocused() && u.output.HasSelection() {
			u.dismissSelection()
			return nil
		}
		if event.Key() == tcell.KeyCtrlU {
			u.toggleUsage()
			return nil
		}
		if event.Key() == tcell.KeyCtrlT {
			u.mouseEnabled = !u.mouseEnabled
			u.app.EnableMouse(u.mouseEnabled)
			if u.mouseEnabled {
				u.write("Mouse capture enabled. Ctrl+T releases it for terminal selection.\n")
			} else {
				u.write("Mouse capture released. Select text and use your terminal's Copy shortcut; Ctrl+T restores mouse controls.\n")
			}
			return nil
		}
		if event.Key() == tcell.KeyCtrlL {
			u.clearTranscript()
			return nil
		}
		if event.Key() == tcell.KeyCtrlN || event.Key() == tcell.KeyCtrlP {
			direction := 1
			if event.Key() == tcell.KeyCtrlP {
				direction = -1
			}
			u.moveUsageCursor(direction)
			return nil
		}
		if event.Key() == tcell.KeyPgDn || event.Key() == tcell.KeyPgUp {
			if !((u.wide && u.usageVisible) || (!u.wide && u.compactUsageShown)) {
				return event
			}
			direction := 1
			if event.Key() == tcell.KeyPgUp {
				direction = -1
			}
			u.scrollUsage(direction)
			return nil
		}
		return event
	})
	u.write("KompoSyn is ready. Chat state is temporary and will be cleared on exit. Run /model to connect a provider.\n")
	u.done = make(chan struct{})
	u.launch(u.approvalEventsLoop)
	u.launch(u.clarificationEventsLoop)
	u.launch(u.activityLoop)
	ready := make(chan struct{})
	var readyOnce sync.Once
	u.app.SetAfterDrawFunc(func(screen tcell.Screen) {
		u.afterDraw(screen)
		readyOnce.Do(func() { close(ready) })
	})
	go func() {
		select {
		case <-ctx.Done():
			select {
			case <-ready:
				u.stop()
			case <-u.done:
			}
		case <-u.done:
		}
	}()
	if p.screen != nil {
		u.app.SetScreen(p.screen)
		width, _ := p.screen.Size()
		u.setTerminalWidth(width)
	}
	err := u.setRoot(u.layout, true).EnableMouse(true).SetFocus(u.input).Run()
	u.runReturned.Store(true)
	close(u.done)
	u.stop()
	u.wg.Wait()
	if err != nil {
		return fmt.Errorf("run terminal UI: %w", err)
	}
	return nil
}

func (u *terminal) afterDraw(screen tcell.Screen) {
	u.restoreSelectionSnapshot(screen)
	if !u.followingTranscript || u.output.HasSelection() || !u.chatRootActive.Load() {
		return
	}
	if u.transcriptNeedsScroll {
		u.scrollTranscriptToEnd()
		u.transcriptNeedsScroll = false
	}
	u.output.Draw(screen)
}

func (u *terminal) scrollTranscriptToEnd() {
	handler := u.output.TextArea.InputHandler()
	setFocus := func(tv.Primitive) {}
	for range len(u.output.GetText(true)) + 1 {
		before, _ := u.output.GetOffset()
		handler(tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModAlt), setFocus)
		after, _ := u.output.GetOffset()
		if after == before {
			break
		}
	}
	for range max(0, u.output.innerHeight()-1) {
		handler(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModAlt), setFocus)
	}
	u.transcriptScrollRow, _ = u.output.GetOffset()
}

func (u *terminal) setRoot(root tv.Primitive, fullscreen bool) *tv.Application {
	u.chatRootActive.Store(root == u.layout)
	return u.app.SetRoot(root, fullscreen)
}

func (u *terminal) writeUser(text string) {
	// A newly submitted turn should follow its prompt and resulting activity,
	// even if modal navigation temporarily paused transcript following.
	u.followingTranscript = true
	u.appendMessage(text, false)
}

func (u *terminal) write(s string)          { u.appendOutput(s, false) }
func (u *terminal) writeAssistant(s string) { u.appendOutput(s, true) }

func (u *terminal) appendOutput(text string, assistant bool) {
	if text == "" || u.output == nil {
		return
	}
	message := assistant
	if len(u.transcript) > 0 && u.transcript[len(u.transcript)-1].activityID == "" && u.transcript[len(u.transcript)-1].assistant == assistant && u.transcript[len(u.transcript)-1].message == message {
		u.transcript[len(u.transcript)-1].text += text
	} else {
		u.transcript = append(u.transcript, outputPart{text: text, assistant: assistant, message: message})
	}
	u.renderTranscript()
}

func (u *terminal) appendMessage(text string, assistant bool) {
	if text == "" || u.output == nil {
		return
	}
	u.transcript = append(u.transcript, outputPart{text: text, assistant: assistant, message: true})
	u.renderTranscript()
}

func (u *terminal) renderTranscript() {
	var text strings.Builder
	for _, part := range u.transcript {
		if part.message {
			if !part.assistant {
				text.WriteString("\nYou: ")
			}
			text.WriteString(part.text)
			if !part.assistant {
				text.WriteString("\n\n")
			}
		} else {
			text.WriteString(part.text)
		}
	}
	newText := text.String()
	preserve := u.output.HasSelection()
	start, end := 0, 0
	if preserve {
		_, start, end = u.output.GetSelection()
	}
	u.output.setContent(newText, preserve, u.followingTranscript, u.transcriptScrollRow)
	u.transcriptNeedsScroll = !preserve && u.followingTranscript
	if preserve {
		u.selectionSnapshot = true
		u.selectionNeedsRestore = true
		u.selectionSnapshotFrom, u.selectionSnapshotTo = start, end
	} else {
		u.selectionSnapshot = false
		u.selectionNeedsRestore = false
	}
}

// Clipboard access is an explicit user action. tcell uses the terminal's
// clipboard protocol; terminals can refuse it, so do not claim confirmation.
func (u *terminal) copyTranscript(all bool) {
	text := u.latestCompletedReply
	if all {
		text = u.copyableTranscript()
	}
	if text == "" {
		u.write("Nothing to copy yet.\n")
		return
	}
	if u.clipboard.enqueue(text) {
		return
	}
	u.write("Clipboard queue is busy. Try copying again shortly.\n")
}

func (u *terminal) copyableTranscript() string {
	var messages []string
	for _, part := range u.transcript {
		if part.message {
			messages = append(messages, part.text)
		}
	}
	return strings.Join(messages, "\n\n")
}

func (u *terminal) queue(update func()) {
	if u.closing.Load() || u.ctx.Err() != nil {
		return
	}
	u.app.QueueUpdateDraw(func() {
		if !u.closing.Load() {
			update()
		}
	})
}
func (u *terminal) writeAsync(s string) {
	u.queue(func() { u.appendOutput(s, false) })
}

func (u *terminal) writeAssistantAsync(s string) {
	u.queue(func() { u.appendOutput(s, true) })
}

func (u *terminal) writeToolActivity(callID, line string) {
	u.queue(func() { u.setToolActivity(callID, line) })
}

func (u *terminal) setToolActivity(callID, line string) {
	for index := len(u.transcript) - 1; index >= 0; index-- {
		if u.transcript[index].activityID == callID {
			u.transcript[index].text = line
			u.renderTranscript()
			return
		}
	}
	requestID, _, _ := strings.Cut(callID, "\x00")
	anchor := -1
	for candidate := len(u.transcript) - 1; candidate >= 0; candidate-- {
		if u.transcript[candidate].turnID == requestID && !u.transcript[candidate].assistant && u.transcript[candidate].message {
			anchor = candidate
			break
		}
	}
	if anchor < 0 {
		return
	}
	index := anchor + 1
	for index < len(u.transcript) && u.transcript[index].turnID == requestID && u.transcript[index].activityID != "" {
		index++
	}
	u.transcript = append(u.transcript, outputPart{})
	copy(u.transcript[index+1:], u.transcript[index:])
	u.transcript[index] = outputPart{text: line, activityID: callID, turnID: requestID}
	u.renderTranscript()
}

func (u *terminal) clearTranscript() {
	u.transcript = nil
	u.followingTranscript = true
	u.transcriptScrollRow = 0
	u.selectionSnapshot = false
	u.selectionNeedsRestore = false
	if u.output != nil {
		u.output.Clear()
		u.output.ScrollToBeginning()
	}
}

func supportedCommands() []command {
	return []command{
		{name: "/model", description: "open provider and model setup", action: "picker"},
		{name: "/help", description: "show available commands", action: "help"},
		{name: "/cancel", description: "stop the active reply", action: "cancel"},
		{name: "/exit", description: "close KompoSyn", action: "exit"},
		{name: "/permissions", description: "inspect and revoke tool grants for this conversation", action: "permissions"},
		{name: "/cd", description: "change the working directory for future relative paths", action: "working-directory"},
		{name: "/plan", description: "show the current conversation plan", action: "plan"},
		{name: "/copy", description: "copy latest completed reply; /copy all copies visible transcript text", action: "copy"},
	}
}

func (u *terminal) suggestionsActive() bool {
	return u.commandList != nil && u.commandList.GetItemCount() > 0
}

func (u *terminal) refreshCommandSuggestions(text string) {
	if u.commandList == nil || u.composer == nil {
		return
	}
	if strings.ContainsAny(text, "\r\n") {
		u.commandItems = nil
		u.commandList.Clear()
		u.composer.ResizeItem(u.commandList, 0, 0)
		return
	}
	query := strings.TrimSpace(text)
	if !strings.HasPrefix(query, "/") || strings.ContainsAny(query, " \t") {
		u.commandItems = nil
		u.commandList.Clear()
		u.composer.ResizeItem(u.commandList, 0, 0)
		return
	}
	prefix := strings.ToLower(query)
	u.commandItems = u.commandItems[:0]
	u.commandList.Clear()
	for _, item := range u.commands {
		if strings.HasPrefix(item.name, prefix) {
			u.commandItems = append(u.commandItems, item)
			u.commandList.AddItem(item.name+"  ·  "+item.description, "", 0, nil)
		}
	}
	if len(u.commandItems) == 0 {
		u.composer.ResizeItem(u.commandList, 0, 0)
		return
	}
	u.commandList.SetCurrentItem(0)
	u.composer.ResizeItem(u.commandList, min(4, len(u.commandItems)), 0)
}

func (u *terminal) dismissCommandSuggestions() {
	if u.commandList != nil {
		u.commandItems = nil
		u.commandList.Clear()
		u.composer.ResizeItem(u.commandList, 0, 0)
	}
}

func (u *terminal) moveCommandSuggestion(delta int) {
	if !u.suggestionsActive() {
		return
	}
	index := u.commandList.GetCurrentItem() + delta
	if index < 0 {
		index = len(u.commandItems) - 1
	} else if index >= len(u.commandItems) {
		index = 0
	}
	u.commandList.SetCurrentItem(index)
}

func (u *terminal) completeCommandSuggestion() {
	if !u.suggestionsActive() {
		return
	}
	index := u.commandList.GetCurrentItem()
	if index < 0 || index >= len(u.commandItems) {
		index = 0
	}
	u.input.SetText(u.commandItems[index].name + " ")
	u.dismissCommandSuggestions()
}

func (u *terminal) selectCommandSuggestion() {
	if !u.suggestionsActive() {
		return
	}
	index := u.commandList.GetCurrentItem()
	if index < 0 || index >= len(u.commandItems) {
		index = 0
	}
	selected := u.commandItems[index].name
	u.dismissCommandSuggestions()
	u.input.SetText(selected)
	u.runCommand(selected)
}

func (u *terminal) updateBanner() {
	if u.header == nil || u.client == nil {
		return
	}
	snapshot := u.client.Snapshot()
	modelName := "No model selected"
	if snapshot.Selected != nil {
		modelName = snapshot.Selected.DisplayName
		if modelName == "" {
			modelName = snapshot.Selected.ID
		}
	}
	if u.terminalWidth > 0 {
		modelName = compactHeaderPath(modelName, u.terminalWidth-24)
	}
	version := snapshot.Version
	if version == "" {
		version = "dev"
	}
	workingDirectory := snapshot.WorkingDirectory
	if workingDirectory == "" {
		workingDirectory = "unavailable"
	}
	readLabel := "File reading unavailable"
	if snapshot.FilesystemReadAvailability.Available {
		readLabel = "File reading available · once approval required"
	} else if reason := compactAvailabilityReason(snapshot.FilesystemReadAvailability.State, snapshot.FilesystemReadAvailability.Reason); reason != "" {
		readLabel += " · " + reason
	}
	toolStatus := renderToolAvailability(snapshot.UpdatePlanAvailability, snapshot.RequestInputAvailability, u.terminalWidth)
	creationScope := snapshot.FilesystemCreationAvailability.Scope.StartupDirectory
	if creationScope == "" {
		creationScope = "unavailable"
	}
	if u.terminalWidth > 0 {
		if u.terminalWidth <= compactHeaderWidth {
			workingDirectory = compactHeaderPath(workingDirectory, 11)
			creationScope = compactHeaderPath(creationScope, 11)
			toolDetail := compactHeaderToolSummary(snapshot.UpdatePlanAvailability, snapshot.RequestInputAvailability)
			creationDetail := compactHeaderCapabilityDetail(snapshot.FilesystemCreationAvailability.CapabilityAvailability)
			creationLabel := "Creation:"
			if u.terminalWidth <= 72 {
				creationLabel = "Create:"
			}
			u.header.SetText(fmt.Sprintf("[white::b]KompoSyn[-:-:-]  [gray]v%s[-]  ·  [white]%s[-]\n[gray]%s[-]\n[gray]Working: %s · Scope: %s[-]\n[gray]Tools: %s · %s %s[-]", tv.Escape(version), tv.Escape(modelName), tv.Escape(readLabel), tv.Escape(safeTerminalText(workingDirectory)), tv.Escape(safeTerminalText(creationScope)), tv.Escape(toolDetail), tv.Escape(creationLabel), tv.Escape(creationDetail)))
			return
		}
		workingDirectory = compactHeaderPath(workingDirectory, u.terminalWidth-21)
		creationScope = compactHeaderPath(creationScope, u.terminalWidth-20)
	}
	creationLabel := renderFilesystemCreationAvailability(snapshot.FilesystemCreationAvailability)
	u.header.SetText(fmt.Sprintf("[white::b]KompoSyn[-:-:-]  [gray]v%s[-]  ·  [white]%s[-]\n[gray]%s[-]\n[gray]Working directory: %s[-]\n[gray]Creation scope: %s[-]\n[gray]%s[-] · [gray]%s[-]", tv.Escape(version), tv.Escape(modelName), tv.Escape(readLabel), tv.Escape(safeTerminalText(workingDirectory)), tv.Escape(safeTerminalText(creationScope)), tv.Escape(toolStatus), tv.Escape(creationLabel)))
}

func compactHeaderToolSummary(plan, input ui.CapabilityAvailability) string {
	planDetail := compactHeaderCapabilityDetail(plan)
	inputDetail := compactHeaderCapabilityDetail(input)
	if planDetail == inputDetail {
		return planDetail
	}
	return "mixed"
}

func renderToolAvailability(plan, input ui.CapabilityAvailability, terminalWidth int) string {
	if terminalWidth <= 0 || terminalWidth > 72 {
		if plan.State == input.State && plan.Available == input.Available && plan.Reason == input.Reason {
			return renderCapabilityState("update_plan/request_user_input", plan)
		}
		return renderCapabilityState("update_plan", plan) + " · " + renderCapabilityState("request_user_input", input)
	}
	planDetail := compactHeaderCapabilityDetail(plan)
	inputDetail := compactHeaderCapabilityDetail(input)
	if plan.State == input.State && plan.Available == input.Available && plan.Reason == input.Reason {
		return "Plan/input: " + planDetail
	}
	planLabel, inputLabel := "Plan: ", "Input: "
	return planLabel + planDetail + " · " + inputLabel + inputDetail
}

func compactHeaderCapabilityDetail(status ui.CapabilityAvailability) string {
	if status.Available {
		return "available"
	}
	switch status.State {
	case "unknown_route":
		return "route unverified"
	case "backend_unavailable":
		return "backend unavailable"
	case "enforcement_unavailable":
		return "auth unavailable"
	case "unsupported_route":
		return "route unsupported"
	case "cleanup_pending":
		return "cleanup pending"
	case "working_directory_unavailable":
		return "no working dir"
	case "no_model":
		return "no model"
	case "not_implemented":
		return "not in build"
	case "not_registered":
		return "not registered"
	case "scope_unavailable":
		return "scope unavailable"
	case "coverage_incomplete":
		return "coverage incomplete"
	case "startup_scope_moved":
		return "restart required"
	}
	return "unavailable"
}

func renderCapabilityState(name string, status ui.CapabilityAvailability) string {
	state := "unavailable"
	if status.Available {
		state = "available"
	} else if reason := compactAvailabilityReason(status.State, status.Reason); reason != "" {
		state += " · " + reason
	}
	return name + " " + state
}

func compactAvailabilityReason(state, reason string) string {
	if reason == "" {
		return ""
	}
	switch state {
	case "unknown_route":
		return "route unverified"
	case "backend_unavailable":
		return "backend unavailable"
	case "enforcement_unavailable":
		return "host authorization unavailable"
	case "unsupported_route":
		return "route unsupported"
	case "cleanup_pending":
		return "wait for cleanup"
	case "working_directory_unavailable":
		return "working directory unavailable; /cd"
	case "no_model":
		return "select model; /model"
	case "not_implemented":
		return "not in this build; /help"
	default:
		return "see /help"
	}
}

func compactHeaderPath(path string, maxCells int) string {
	if maxCells < 5 || runewidth.StringWidth(path) <= maxCells {
		return path
	}
	remaining := maxCells - runewidth.StringWidth("…")
	leftCells := remaining / 2
	rightCells := remaining - leftCells
	left := runewidth.Truncate(path, leftCells, "")
	right := runewidth.TruncatePrefix(path, rightCells, "")
	return left + "…" + right
}

func renderCapabilityAvailability(name string, status ui.CapabilityAvailability) string {
	label := "unavailable"
	if status.Available {
		label = "available"
	}
	reason := status.Reason
	if reason == "" {
		reason = "availability has not been inspected."
	}
	return name + " " + label + " · " + safeTerminalText(reason)
}

func renderFilesystemReadAvailability(status ui.FilesystemReadAvailability) string {
	if status.Available {
		reason := status.Reason
		if reason == "" {
			reason = "Exact-file reads still require explicit once approval."
		}
		return "File reading available · " + safeTerminalText(reason)
	}
	if status.Reason == "" {
		return "File reading unavailable · availability has not been inspected."
	}
	return "File reading unavailable · " + safeTerminalText(status.Reason)
}

func renderFilesystemCreationAvailability(status ui.FilesystemCreationAvailability) string {
	if status.Available {
		return "File creation available · explicit once approval required"
	}
	if status.Reason == "" {
		return "File creation unavailable · capability is not enabled"
	}
	return "File creation unavailable · " + safeTerminalText(status.Reason)
}

func renderPlan(steps []ui.PlanStep) string {
	if len(steps) == 0 {
		return ""
	}
	var text strings.Builder
	for i, step := range steps {
		if i > 0 {
			text.WriteByte('\n')
		}
		fmt.Fprintf(&text, "[%s] %s", safeTerminalText(step.Status), safeTerminalText(step.Step))
	}
	return text.String()
}

func (u *terminal) updatePlanDisplay(steps []ui.PlanStep) {
	if u.planPane == nil || u.layout == nil {
		return
	}
	text := renderPlan(steps)
	if text == "" {
		u.planPane.SetText("No active plan.")
		u.layout.ResizeItem(u.planPane, 0, 0)
		return
	}
	u.planPane.SetText(text)
	u.layout.ResizeItem(u.planPane, 4, 0)
}

func (u *terminal) showPlan() {
	steps := u.client.Snapshot().Plan
	text := renderPlan(steps)
	if text == "" {
		text = "No plan has been set in this conversation."
	}
	view := tv.NewTextView().SetScrollable(true).SetDynamicColors(false).SetText(text)
	view.SetBorder(true).SetTitle(" Current conversation plan · memory only ")
	form := tv.NewForm().AddButton("Back", func() { u.returnToChat() })
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(form)
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			u.returnToChat()
			return nil
		}
		return event
	})
	layout := tv.NewFlex().SetDirection(tv.FlexRow).AddItem(view, 0, 1, true).AddItem(form, 3, 0, false)
	layout.SetBorder(true).SetTitle(" /plan ")
	u.setRoot(layout, true).SetFocus(view)
}

func (u *terminal) updateUsage() {
	if u.usagePane == nil || u.client == nil {
		return
	}
	usage := u.client.Snapshot().Usage
	// Page one model at a time in both layouts. A fixed column width does not
	// imply enough height for every wrapped model row.
	selected := u.usageCursor
	text := renderUsage(usage, selected)
	if !u.wide && u.compactUsageShown {
		text = renderUsage(usage, u.usageCursor)
	}
	u.usagePane.SetText(text)
	u.usagePane.ScrollToBeginning()
	if u.usageCompact != nil {
		u.usageCompact.SetText(text)
		u.usageCompact.ScrollToBeginning()
		if u.compactUsageShown {
			u.composer.ResizeItem(u.usageCompact, compactUsageVisibleRows(text, u.terminalWidth), 0)
		}
	}
}

func (u *terminal) scrollUsage(direction int) {
	view := u.usagePane
	if !u.wide && u.compactUsageShown {
		view = u.usageCompact
	}
	if view == nil {
		return
	}
	row, _ := view.GetScrollOffset()
	_, _, _, height := view.GetRect()
	step := max(1, height-3)
	view.ScrollTo(max(0, row+direction*step), 0)
}

func (u *terminal) moveUsageCursor(delta int) {
	count := len(u.client.Snapshot().Usage)
	if count == 0 {
		return
	}
	u.usageCursor = (u.usageCursor + delta + count) % count
	u.updateUsage()
	if !u.wide && u.compactUsageShown {
		u.composer.ResizeItem(u.usageCompact, compactUsageVisibleRows(u.usageCompact.GetText(true), u.terminalWidth), 0)
	}
}

func renderUsage(items []ui.ModelUsage, selected int) string {
	if len(items) == 0 {
		return "No model usage yet.\nCtrl+U: show usage"
	}
	start, end := 0, len(items)
	if selected >= 0 {
		selected %= len(items)
		start, end = selected, selected+1
	}
	var b strings.Builder
	if selected >= 0 {
		fmt.Fprintf(&b, "Model %d/%d · Ctrl+N/P\n", start+1, len(items))
	}
	for i := start; i < end; i++ {
		item := items[i]
		fmt.Fprintf(&b, "%s / %s\nInput: %s\nOutput: %s\nCached read: %s\nCache write: %s\n",
			tv.Escape(item.Provider), tv.Escape(item.ModelID), formatMetric(item.Input), formatMetric(item.Output), formatMetric(item.CachedRead), formatMetric(item.CacheWrite))
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func formatMetric(metric ui.MetricUsage) string {
	if !metric.Known {
		return "unknown"
	}
	value := compactCount(metric.Tokens)
	if metric.Partial {
		value += " (partial)"
	}
	return value
}

func compactCount(value int64) string {
	if value < 1000 {
		return fmt.Sprintf("%d", value)
	}
	unit, suffix := int64(1000), "K"
	if value >= 999_950 {
		unit, suffix = 1_000_000, "M"
	}
	if value >= 999_950_000 {
		unit, suffix = 1_000_000_000, "B"
	}
	whole, remainder := value/unit, value%unit
	tenth := (remainder*10 + unit/2) / unit
	if tenth == 10 {
		whole++
		tenth = 0
	}
	if tenth == 0 {
		return fmt.Sprintf("%d%s", whole, suffix)
	}
	return fmt.Sprintf("%d.%d%s", whole, tenth, suffix)
}

func compactUsageRows(text string, width int) int {
	innerWidth := max(1, width-2)
	rows := 0
	for _, line := range strings.Split(text, "\n") {
		rows += max(1, (len(line)+innerWidth-1)/innerWidth)
	}
	return max(2, rows)
}

func compactUsageVisibleRows(text string, width int) int {
	return min(5, compactUsageRows(text, width))
}

func (u *terminal) toggleUsage() {
	if !u.wide {
		u.compactUsageShown = !u.compactUsageShown
		u.updateUsage()
		if u.compactUsageShown {
			u.composer.ResizeItem(u.usageCompact, compactUsageVisibleRows(u.usageCompact.GetText(true), u.terminalWidth), 0)
		} else {
			u.composer.ResizeItem(u.usageCompact, 0, 0)
		}
		return
	}
	u.usageVisible = !u.usageVisible
	if u.usageVisible {
		u.body.ResizeItem(u.usagePane, 28, 0)
	} else {
		u.body.ResizeItem(u.usagePane, 0, 0)
	}
}

func (u *terminal) setTerminalWidth(width int) {
	wide := width >= usageWideThreshold
	u.terminalWidth = width
	u.updateBanner()
	if u.layout != nil && u.header != nil {
		headerRows := expandedHeaderRows
		if width > 0 && width <= compactHeaderWidth {
			headerRows = compactHeaderRows
		}
		u.layout.ResizeItem(u.header, headerRows, 0)
	}
	if u.body == nil || u.usagePane == nil {
		return
	}
	if u.layoutReady && wide == u.wide {
		if !wide && u.compactUsageShown {
			u.composer.ResizeItem(u.usageCompact, compactUsageVisibleRows(u.usageCompact.GetText(true), width), 0)
		}
		return
	}
	u.layoutReady = true
	u.wide = wide
	if wide {
		u.compactUsageShown = false
		u.composer.ResizeItem(u.usageCompact, 0, 0)
		if u.usageVisible {
			u.body.ResizeItem(u.usagePane, 28, 0)
		} else {
			u.body.ResizeItem(u.usagePane, 0, 0)
		}
	} else {
		u.body.ResizeItem(u.usagePane, 0, 0)
		u.compactUsageShown = false
		u.composer.ResizeItem(u.usageCompact, 0, 0)
	}
}
func (u *terminal) launch(work func()) {
	u.lifecycleMu.Lock()
	if u.stopping {
		u.lifecycleMu.Unlock()
		return
	}
	u.wg.Add(1)
	u.lifecycleMu.Unlock()
	go func() { defer u.wg.Done(); work() }()
}
func (u *terminal) stop() {
	u.stopOnce.Do(func() {
		u.lifecycleMu.Lock()
		u.stopping = true
		u.lifecycleMu.Unlock()
		u.closing.Store(true)
		u.cancel()
		u.client.Cancel()
		go func() {
			u.wg.Wait()
			if !u.runReturned.Load() {
				u.app.Stop()
			}
		}()
	})
}

// Prompt recall belongs to the composer, independently of conversation context
// and the visible transcript. Nothing is persisted or submitted by navigation.
func (u *terminal) resetPromptNavigation() {
	u.browsingPrompts = false
	u.promptHistoryIndex = len(u.promptHistory)
	u.promptHistoryDraft = ""
}

func (u *terminal) rememberPrompt(text string) {
	u.promptHistory = append(u.promptHistory, text)
	u.resetPromptNavigation()
}

func (u *terminal) recallPrompt(direction int) {
	if len(u.promptHistory) == 0 {
		return
	}
	if !u.browsingPrompts {
		if direction > 0 {
			return
		}
		u.promptHistoryDraft = u.input.GetText()
		u.promptHistoryIndex = len(u.promptHistory)
		u.browsingPrompts = true
	}
	u.promptHistoryIndex = max(0, min(len(u.promptHistory), u.promptHistoryIndex+direction))
	if u.promptHistoryIndex == len(u.promptHistory) {
		draft := u.promptHistoryDraft
		u.resetPromptNavigation()
		u.input.SetText(draft)
		return
	}
	u.input.SetText(u.promptHistory[u.promptHistoryIndex])
}

func (u *terminal) submit() {
	text := u.input.GetText()
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return
	}
	if !strings.ContainsAny(text, "\r\n") && strings.HasPrefix(trimmed, "/") {
		u.runCommand(trimmed)
		return
	}
	snapshot := u.client.Snapshot()
	if snapshot.Selected == nil {
		u.write("Choose a model first with /model. Your draft is preserved.\n")
		return
	}
	if snapshot.Active {
		u.write("A reply is active. Your draft is preserved; press Ctrl+C to cancel.\n")
		return
	}
	u.rememberPrompt(text)
	u.input.SetText("")
	u.writeUser(text)
	u.launch(func() {
		var streamedMu sync.Mutex
		var streamed strings.Builder
		turn, err := u.client.Send(u.ctx, text, func(delta string) {
			streamedMu.Lock()
			streamed.WriteString(delta)
			streamedMu.Unlock()
			u.writeAssistantAsync(delta)
		})
		streamedMu.Lock()
		streamedText := streamed.String()
		streamedMu.Unlock()
		u.queue(func() {
			for index := len(u.transcript) - 1; index >= 0; index-- {
				if !u.transcript[index].assistant && u.transcript[index].message && u.transcript[index].turnID == "" {
					u.transcript[index].turnID = turn.RequestID
					break
				}
			}
		})
		if turn.Text != "" {
			u.queue(func() {
				if streamedText == "" {
					u.appendOutput(turn.Text, true)
				} else if strings.HasPrefix(turn.Text, streamedText) {
					u.appendOutput(strings.TrimPrefix(turn.Text, streamedText), true)
				}
				// Reconcile the final result after queued deltas so the completed
				// answer remains visible even if a platform dropped a stream redraw.
				u.renderTranscript()
			})
		}
		if turn.Outcome == modelprovider.OutcomeCompleted && err == nil {
			completed := turn.Text
			if completed == "" {
				completed = ""
			}
			u.queue(func() {
				u.latestCompletedReply = completed
				u.followingTranscript = true
				u.renderTranscript()
				u.transcriptNeedsScroll = true
			})
		}
		for _, activity := range turn.ToolActivities {
			u.writeToolActivity(toolActivityOutputID(turn.RequestID, activity.CallID), formatToolActivity(activity))
		}
		u.writeAsync("\n")
		if turn.Outcome == modelprovider.OutcomeRefused {
			if turn.Refusal != "" {
				u.writeAsync("Provider refusal: " + turn.Refusal + "\n")
			} else {
				u.writeAsync("The provider refused this request.\n")
			}
		}
		u.writeAsync(outcomeStatus(turn, err))
		u.queue(func() {
			u.updateUsage()
			u.updateBanner()
		})
	})
}

func (u *terminal) runCommand(text string) {
	u.resetPromptNavigation()
	trimmed := strings.TrimSpace(text)
	name := strings.Fields(trimmed)[0]
	if name == "/model" && trimmed != "/model" {
		u.input.SetText("")
		u.write("Use /model to open the provider and model picker. No command arguments were used.\n")
		return
	}
	var selected *command
	for i := range u.commands {
		if u.commands[i].name == name {
			selected = &u.commands[i]
			break
		}
	}
	if selected == nil {
		u.write("Unknown command. Use /help.\n")
		u.input.SetText("")
		return
	}
	switch selected.action {
	case "copy":
		if trimmed != "/copy" && trimmed != "/copy all" {
			u.write("Use /copy for the last reply or /copy all for the transcript.\n")
		} else {
			u.copyTranscript(trimmed == "/copy all")
		}
	case "permissions":
		u.openPermissions(false, false)
	case "plan":
		u.showPlan()
	case "picker":
		u.openPicker()
	case "help":
		snapshot := u.client.Snapshot()
		readStatus := renderFilesystemReadAvailability(snapshot.FilesystemReadAvailability)
		creationStatus := renderFilesystemCreationAvailability(snapshot.FilesystemCreationAvailability)
		creationScope := snapshot.FilesystemCreationAvailability.Scope.StartupDirectory
		if creationScope == "" {
			creationScope = "unavailable"
		}
		planStatus := renderCapabilityAvailability("update_plan", snapshot.UpdatePlanAvailability)
		inputStatus := renderCapabilityAvailability("request_user_input", snapshot.RequestInputAvailability)
		editStatus := renderCapabilityAvailability("apply_patch edit", snapshot.FilesystemEditAvailability)
		u.write("Commands: /model /cd <path> /help /cancel /exit /permissions /plan /copy\nFile reading: " + readStatus + " Each read needs once approval; approved contents may be sent to the provider and may recur.\n" + creationStatus + "\nCreation scope: " + safeTerminalText(creationScope) + " (fixed at launch; /cd and conversation reset do not change it).\nTool availability: " + planStatus + "; " + inputStatus + "; " + editStatus + ". Deletion, rename, and shell capabilities are not registered.\nKeys: Up/Down history; Ctrl+L clear; Ctrl+U usage; Ctrl+C copy/cancel; Esc selection.\nThe working directory resolves relative paths. Selecting or displaying a directory grants no file access or write permission.\n")
	case "working-directory":
		path := strings.TrimSpace(strings.TrimPrefix(trimmed, "/cd"))
		if path == "" {
			u.write("Usage: /cd <path>. The path may be absolute or relative to the current working directory; ~ expands to your home directory.\n")
			u.input.SetText(trimmed)
			u.app.SetFocus(u.input)
			u.updateBanner()
			return
		}
		if err := u.client.ChangeWorkingDirectory(u.ctx, path); err != nil {
			u.write("Working directory unchanged: " + safeTerminalText(err.Error()) + "\n")
			u.input.SetText(trimmed)
			u.app.SetFocus(u.input)
			u.updateBanner()
			return
		}
		workingDirectory := u.client.Snapshot().WorkingDirectory
		u.write("Working directory changed to: " + safeTerminalText(workingDirectory) + "\n")
		u.updateBanner()
		u.app.SetFocus(u.input)
	case "cancel":
		u.client.Cancel()
		u.write("Cancellation requested.\n")
	case "exit":
		u.stop()
	}
	u.input.SetText("")
}

func (u *terminal) openPicker() {
	u.pickerInput = tv.NewInputField().SetLabel("Filter models and actions: ").SetFieldWidth(0).SetText(u.pickerQuery).SetChangedFunc(func(v string) { u.pickerQuery = v; u.rebuildPicker() })
	u.picker = tv.NewList().ShowSecondaryText(true)
	u.modelList = tv.NewList().ShowSecondaryText(true)
	for _, list := range []*tv.List{u.picker, u.modelList} {
		list.SetSelectedFocusOnly(true)
	}
	u.pickerStatus = tv.NewTextView()
	actionHeading := tv.NewTextView().SetText("PROVIDER ACTIONS")
	modelHeading := tv.NewTextView().SetText("AVAILABLE MODELS")
	u.pickerLayout = tv.NewFlex().SetDirection(tv.FlexRow).AddItem(u.pickerInput, 1, 0, true).AddItem(actionHeading, 1, 0, false).AddItem(u.picker, 6, 0, false).AddItem(modelHeading, 1, 0, false).AddItem(u.modelList, 0, 1, false).AddItem(u.pickerStatus, 2, 0, false)
	u.pickerLayout.SetBorder(true).SetTitle(" /model · Select a model or manage providers ")
	u.pickerInput.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			u.app.SetFocus(u.picker)
		} else if key == tcell.KeyEscape {
			u.returnToChat()
		}
	})
	u.pickerInput.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			u.app.SetFocus(u.picker)
			return nil
		case tcell.KeyBacktab:
			u.app.SetFocus(u.modelList)
			return nil
		}
		return event
	})
	u.picker.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			u.returnToChat()
			return nil
		}
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(u.modelList)
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(u.pickerInput)
			return nil
		}
		return event
	})
	u.modelList.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			u.returnToChat()
			return nil
		}
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(u.pickerInput)
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(u.picker)
			return nil
		}
		return event
	})
	u.rebuildPicker()
	u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
	u.refreshModels()
}

func (u *terminal) rebuildPicker() {
	if u.picker == nil || u.modelList == nil {
		return
	}
	selected := u.client.Snapshot().Selected
	query := strings.ToLower(strings.TrimSpace(u.pickerQuery))
	u.entries = nil
	u.modelEntries = nil
	u.picker.Clear()
	u.modelList.Clear()
	addAction := func(e entry, secondary string, shortcut rune) {
		u.entries = append(u.entries, e)
		u.picker.AddItem(e.label, secondary, shortcut, func() { u.activate(e) })
	}
	addAction(entry{label: "＋ Add New Provider", action: "add"}, "Choose ChatGPT sign-in or an API key", 'a')
	addAction(entry{label: "↻ Refresh Models", action: "refresh"}, "Fetch the current provider catalogs", 'r')
	addAction(entry{label: "⚙ Manage Providers", action: "manage"}, "Review profile metadata, replace keys, or remove profiles", 'p')
	addModel := func(e entry, secondary string) {
		u.modelEntries = append(u.modelEntries, e)
		u.modelList.AddItem(e.label, secondary, 0, func() { u.activate(e) })
	}
	for _, m := range u.discovery.Models {
		mark := ""
		if selected != nil && selected.Key == m.Key {
			mark = " ✓ current"
		}
		compat := string(m.Compatibility)
		if compat == "" {
			compat = "unknown"
		}
		label := fmt.Sprintf("%s · %s · %s%s", m.Provider, m.ProfileLabel, m.DisplayName, mark)
		secondary := fmt.Sprintf("%s · %s · %s", m.ProfileID, m.ID, compat)
		e := entry{label: label, action: "select", model: &m}
		if query == "" || strings.Contains(strings.ToLower(label+" "+secondary), query) {
			addModel(e, secondary)
		}
	}
	if len(u.discovery.Models) == 0 {
		u.pickerStatus.SetText("No models discovered yet. Add a provider or refresh after configuring one.")
	} else {
		u.pickerStatus.SetText("Models with unknown capability are unverified; model lists do not promise text-chat access. Refresh checks live credentials.")
	}
	for _, f := range u.discovery.Failures {
		message := f.Message
		if message == "" {
			message = failureText(f.Outcome)
		}
		u.pickerStatus.SetText(u.pickerStatus.GetText(true) + fmt.Sprintf("\n%s (%s): %s", f.Label, f.Provider, message))
	}
}

func (u *terminal) activate(e entry) {
	switch e.action {
	case "add":
		u.addProvider()
	case "refresh":
		u.refreshModels()
	case "manage":
		u.manageProviders()
	case "select":
		if e.model != nil {
			u.selectModel(*e.model)
		}
	}
}
func (u *terminal) refreshModels() {
	u.pickerStatus.SetText("Refreshing model catalogs…")
	u.launch(func() {
		d, err := u.client.Discover(u.ctx)
		u.queue(func() {
			if err != nil {
				u.pickerStatus.SetText("Model discovery failed: " + err.Error())
				return
			}
			u.discovery = d
			u.rebuildPicker()
			u.updateBanner()
			u.updateUsage()
			if len(d.Models) > 0 && len(d.Failures) == 0 {
				u.pickerStatus.SetText("Live discovery completed. Unknown capability means text-chat support is unverified.")
			}
		})
	})
}

func (u *terminal) addProvider() {
	choose := func(providerID string) {
		methods := u.client.AuthMethods(providerID)
		options := make([]string, 0, len(methods))
		for _, method := range methods {
			if method == "oauth" && providerID == "openai" {
				options = append(options, "Continue with ChatGPT")
			} else if method == "api_key" {
				options = append(options, "API key")
			}
		}
		if len(options) > 1 {
			modal := tv.NewModal().SetText("Choose an authentication method for " + providerID + ".").AddButtons(options).SetDoneFunc(func(_ int, label string) {
				if label == "Continue with ChatGPT" {
					u.startOpenAILogin("")
					return
				}
				u.addAPIKeyProvider(providerID)
			})
			u.setRoot(modal, true)
			return
		}
		u.addAPIKeyProvider(providerID)
	}
	back := func() { u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput) }
	list := tv.NewList().ShowSecondaryText(true)
	list.SetBorder(true).SetTitle(" Add New Provider · ↑/↓ then Enter · or press a letter · Esc cancels ")
	list.AddItem("OpenAI — ChatGPT sign-in or API key", "Choose how to connect your OpenAI account.", 'o', func() { choose("openai") })
	list.AddItem("Anthropic — API key required", "Claude subscription sign-in is unavailable in KompoSyn.", 'a', func() { choose("anthropic") })
	list.AddItem("Cancel", "Return to model selection.", 'c', back)
	list.SetDoneFunc(back)
	u.setRoot(list, true).SetFocus(list)
}

func (u *terminal) addAPIKeyProvider(providerID string) {
	label := tv.NewInputField().SetLabel("Profile label: ").SetFieldWidth(32)
	key := tv.NewInputField().SetLabel("API key: ").SetFieldWidth(40).SetMaskCharacter('•')
	org := tv.NewInputField().SetLabel("OpenAI organization (optional): ").SetFieldWidth(36)
	project := tv.NewInputField().SetLabel("OpenAI project (optional): ").SetFieldWidth(36)
	form := tv.NewForm()
	form.SetButtonActivatedStyle(tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true))
	form.SetBorder(true)
	form.SetTitle(" Add provider · API key is stored locally as plaintext ")
	form.AddFormItem(label)
	form.AddFormItem(key)
	form.AddFormItem(org)
	form.AddFormItem(project)
	form.AddButton("Validate and save", func() {
		op := u.beginCredentialOperation()
		candidate := key.GetText()
		key.SetText("")
		name := strings.TrimSpace(label.GetText())
		route := map[string]string{}
		if providerID == "openai" {
			if v := strings.TrimSpace(org.GetText()); v != "" {
				route["organization"] = v
			}
			if v := strings.TrimSpace(project.GetText()); v != "" {
				route["project"] = v
			}
		}
		u.launch(func() {
			profiles, err := u.client.Profiles(op.ctx)
			id := profileID(providerID, name, profiles)
			if err == nil && op.ctx.Err() == nil {
				err = u.client.AddProfile(op.ctx, id, providerID, name, candidate, route)
			} else if err == nil {
				err = op.ctx.Err()
			}
			candidate = ""
			u.queue(func() {
				if u.credentialOp != op {
					return
				}
				u.cancelCredentialOperation(op)
				if err != nil {
					u.showMessage("Provider was not saved", err.Error(), func() { u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput) })
					return
				}
				u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
				u.writePickerNotice("Saved profile " + id + ". Choose a discovered model explicitly.")
				u.refreshModels()
			})
		})
	})
	form.AddButton("Cancel", func() {
		u.cancelCredentialOperation(u.credentialOp)
		key.SetText("")
		u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
	})
	u.setRoot(form, true).SetFocus(label)
}

func (u *terminal) startOpenAILogin(profileID string) {
	op := u.beginCredentialOperation()
	attempt, err := u.client.StartLogin(op.ctx, "openai", "oauth", profileID)
	if err != nil {
		u.cancelCredentialOperation(op)
		u.showMessage("Could not start ChatGPT sign-in", err.Error(), func() { u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput) })
		return
	}
	op.loginID = attempt.ID
	baseText := "OpenAI will ask you to authorize eligible inference to use your ChatGPT plan. Sign-in alone does not guarantee eligibility. KompoSyn will return here after sign-in; no chat prompt is sent during setup."
	modal := tv.NewModal().SetText(baseText).AddButtons([]string{"Cancel sign-in"}).SetDoneFunc(func(_ int, _ string) {
		u.cancelCredentialOperation(op)
		u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
		u.writePickerNotice("ChatGPT sign-in canceled.")
	})
	u.setRoot(modal, true)
	u.launch(func() {
		for event := range attempt.Events {
			message := event.Message
			u.queue(func() {
				if u.credentialOp == op && message != "" {
					modal.SetText(baseText + "\n" + message)
				}
			})
		}
	})
	u.launch(func() {
		result := <-attempt.Done
		u.queue(func() {
			if u.credentialOp != op {
				return
			}
			u.cancelCredentialOperation(op)
			if result.Err != nil {
				u.showMessage("ChatGPT sign-in did not complete", result.Err.Error(), func() { u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput) })
				return
			}
			u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
			u.writePickerNotice("Sign-in completed for " + result.Account + ". Review the profile's connection and permission status, then choose a model explicitly.")
			u.refreshModels()
		})
	})
}

func (u *terminal) manageProviders() {
	u.launch(func() {
		profiles, err := u.client.Profiles(u.ctx)
		u.queue(func() {
			if err != nil {
				u.writePickerNotice("Could not read provider profiles: " + err.Error())
				return
			}
			if len(profiles) == 0 {
				u.showMessage("No providers configured", "Use Add New Provider to connect an account.", func() { u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput) })
				return
			}
			list := tv.NewList().ShowSecondaryText(true)
			list.SetBorder(true).SetTitle(" Manage Providers · no credentials are shown ")
			for _, p := range profiles {
				p := p
				secondary := p.Provider + " · " + p.ID + " · " + p.AuthType
				if p.AuthType == "oauth" {
					secondary = p.Account + " · " + p.Status
				}
				list.AddItem(p.Label, secondary, 0, func() { u.manageProfile(p) })
			}
			list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
				if event.Key() == tcell.KeyEscape {
					u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
					return nil
				}
				return event
			})
			u.setRoot(list, true)
		})
	})
}
func (u *terminal) manageProfile(p ui.Profile) {
	if p.AuthType == "oauth" {
		u.manageOAuthProfile(p)
		return
	}
	modal := tv.NewModal().SetText(p.Label + "\n" + p.Provider + " · " + p.ID + "\nRemoving this local profile does not revoke the provider key.").AddButtons([]string{"Replace API key", "Remove profile", "Back"}).SetDoneFunc(func(_ int, label string) {
		switch label {
		case "Replace API key":
			u.replaceProfile(p)
		case "Remove profile":
			u.confirmRemove(p)
		default:
			u.manageProviders()
		}
	})
	u.setRoot(modal, true)
}

func (u *terminal) manageOAuthProfile(p ui.Profile) {
	status := "Connection: " + p.Status
	for _, permission := range p.Permissions {
		status += "\n" + permission.Name + ": " + permission.State
	}
	modal := tv.NewModal().SetText(p.Account + "\n" + status + "\nEligible requests use your ChatGPT plan. Manage usage in ChatGPT Settings.").AddButtons([]string{"Reconnect / enable plan usage", "Manage usage", "Disconnect and keep registration", "Remove registration", "Back"}).SetDoneFunc(func(_ int, label string) {
		switch label {
		case "Reconnect / enable plan usage":
			u.startOpenAILogin(p.ID)
		case "Manage usage":
			u.launch(func() {
				err := u.client.OpenUsage(u.ctx)
				if err != nil {
					u.queue(func() { u.showMessage("Could not open usage settings", err.Error(), func() { u.manageProviders() }) })
				}
			})
		case "Disconnect and keep registration":
			u.disconnectOAuth(p, false)
		case "Remove registration":
			u.disconnectOAuth(p, true)
		default:
			u.manageProviders()
		}
	})
	u.setRoot(modal, true)
}

func (u *terminal) disconnectOAuth(p ui.Profile, remove bool) {
	op := u.beginCredentialOperation()
	u.launch(func() {
		result, err := u.client.Disconnect(op.ctx, p.Provider, p.AuthType, p.ID, remove, false)
		u.queue(func() {
			if u.credentialOp != op {
				return
			}
			if errors.Is(err, ui.ErrConversationReset) {
				question := "Disconnecting this selected account clears the current temporary chat. Continue?"
				if remove {
					question = "Removing this selected account clears the current temporary chat. Continue?"
				}
				modal := tv.NewModal().SetText(question).AddButtons([]string{"Continue", "Cancel"}).SetDoneFunc(func(index int, _ string) {
					if index != 0 {
						u.cancelCredentialOperation(op)
						u.manageProviders()
						return
					}
					u.launch(func() {
						confirmedResult, confirmedErr := u.client.Disconnect(op.ctx, p.Provider, p.AuthType, p.ID, remove, true)
						u.queue(func() { u.finishOAuthDisconnect(op, p, confirmedResult, confirmedErr, remove) })
					})
				})
				u.setRoot(modal, true)
				return
			}
			u.finishOAuthDisconnect(op, p, result, err, remove)
		})
	})
}

func (u *terminal) finishOAuthDisconnect(op *credentialOperation, p ui.Profile, result ui.DisconnectResult, err error, remove bool) {
	if u.credentialOp != op {
		return
	}
	u.cancelCredentialOperation(op)
	if result.LocalTokensRemoved {
		u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
		message := "ChatGPT tokens were removed locally."
		if remove {
			message = "The local ChatGPT registration and tokens were removed."
		}
		if !result.RemoteRevocationConfirmed {
			message += " Remote revocation was not confirmed; disconnect the app in ChatGPT Settings if needed."
		}
		u.writePickerNotice(message)
		u.refreshModels()
		return
	}
	if err != nil {
		u.showMessage("ChatGPT profile was not disconnected", err.Error(), func() { u.manageProfile(p) })
		return
	}
	u.manageProviders()
}
func (u *terminal) replaceProfile(p ui.Profile) {
	label := tv.NewInputField().SetLabel("Profile label: ").SetText(p.Label)
	key := tv.NewInputField().SetLabel("New API key: ").SetMaskCharacter('•')
	form := tv.NewForm()
	form.SetButtonActivatedStyle(tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true))
	form.SetBorder(true)
	form.SetTitle(" Replace API key ")
	form.AddFormItem(label)
	form.AddFormItem(key)
	form.AddButton("Validate and replace", func() {
		op := u.beginCredentialOperation()
		value := key.GetText()
		labelValue := label.GetText()
		key.SetText("")
		u.launch(func() {
			err := u.client.ReplaceProfile(op.ctx, p.ID, labelValue, value, nil, false)
			u.queue(func() {
				if u.credentialOp != op {
					return
				}
				if errors.Is(err, ui.ErrConversationReset) {
					u.confirmReplace(p, labelValue, value, op)
					return
				}
				value = ""
				u.cancelCredentialOperation(op)
				if err != nil {
					u.showMessage("Credential was not replaced", err.Error(), func() { u.manageProviders() })
					return
				}
				u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
				u.writePickerNotice("Credential replaced. Select a model again.")
				u.refreshModels()
			})
		})
	})
	form.AddButton("Cancel", func() {
		u.cancelCredentialOperation(u.credentialOp)
		key.SetText("")
		u.manageProviders()
	})
	u.setRoot(form, true)
}
func (u *terminal) confirmReplace(p ui.Profile, label, key string, op *credentialOperation) {
	modal := tv.NewModal().SetText("This profile is used by the current conversation. Replace it and clear chat history?").AddButtons([]string{"Replace and start fresh", "Cancel"}).SetDoneFunc(func(i int, _ string) {
		if i != 0 {
			key = ""
			u.cancelCredentialOperation(op)
			u.manageProviders()
			return
		}
		u.launch(func() {
			err := u.client.ReplaceProfile(op.ctx, p.ID, label, key, nil, true)
			key = ""
			u.queue(func() {
				if u.credentialOp != op {
					return
				}
				u.cancelCredentialOperation(op)
				if err != nil {
					u.showMessage("Credential was not replaced", err.Error(), func() { u.manageProviders() })
					return
				}
				u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
				u.writePickerNotice("Credential replaced. Choose a model for the new chat.")
				u.refreshModels()
			})
		})
	})
	u.setRoot(modal, true)
}
func (u *terminal) confirmRemove(p ui.Profile) {
	modal := tv.NewModal().SetText("Remove local profile " + p.Label + "? The upstream API key remains active.").AddButtons([]string{"Remove", "Cancel"}).SetDoneFunc(func(i int, _ string) {
		if i != 0 {
			u.manageProviders()
			return
		}
		u.launch(func() {
			err := u.client.RemoveProfile(p.ID, false)
			u.queue(func() {
				if errors.Is(err, ui.ErrConversationReset) {
					u.confirmRemoveAndReset(p)
					return
				}
				if err != nil {
					u.showMessage("Profile was not removed", err.Error(), func() { u.manageProviders() })
					return
				}
				u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
				u.writePickerNotice("Profile removed locally.")
				u.refreshModels()
			})
		})
	})
	u.setRoot(modal, true)
}
func (u *terminal) confirmRemoveAndReset(p ui.Profile) {
	modal := tv.NewModal().SetText("Removing this selected profile will also clear the current chat. Continue?").AddButtons([]string{"Remove and start fresh", "Cancel"}).SetDoneFunc(func(i int, _ string) {
		if i != 0 {
			u.manageProviders()
			return
		}
		u.launch(func() {
			err := u.client.RemoveProfile(p.ID, true)
			u.queue(func() {
				if err != nil {
					u.showMessage("Profile was not removed", err.Error(), func() { u.manageProviders() })
					return
				}
				u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
				u.writePickerNotice("Profile removed. Choose a model for a new chat.")
				u.refreshModels()
			})
		})
	})
	u.setRoot(modal, true)
}

func (u *terminal) selectModel(m ui.Model) {
	u.launch(func() {
		err := u.client.Select(u.ctx, m.Key, false)
		if errors.Is(err, ui.ErrConversationReset) {
			u.queue(func() { u.confirmSelection(m) })
			return
		}
		u.queue(func() {
			if err != nil {
				u.writePickerNotice("Model selection failed: " + err.Error())
				return
			}
			u.returnToChat()
			u.updateBanner()
			u.updateUsage()
			u.write(fmt.Sprintf("Selected %s · %s · %s (%s capability).\n", m.Provider, m.ProfileLabel, m.ID, m.Compatibility))
		})
	})
}
func (u *terminal) confirmSelection(m ui.Model) {
	modal := tv.NewModal().SetText("Changing provider/model/profile starts a fresh in-memory conversation. Continue?").AddButtons([]string{"Start fresh", "Cancel"}).SetDoneFunc(func(i int, _ string) {
		if i != 0 {
			u.setRoot(u.pickerLayout, true).SetFocus(u.pickerInput)
			return
		}
		u.launch(func() {
			err := u.client.Select(u.ctx, m.Key, true)
			u.queue(func() {
				if err != nil {
					u.writePickerNotice("Model selection failed: " + err.Error())
					return
				}
				u.returnToChat()
				u.updateBanner()
				u.updateUsage()
				u.write("Previous chat cleared. Selected " + m.Provider + " · " + m.ProfileLabel + " · " + m.ID + ".\n")
			})
		})
	})
	u.setRoot(modal, true)
}

func (u *terminal) returnToChat() {
	u.permissionsLoadGeneration++
	u.permissionsVisible = false
	u.permissionsFromApproval = false
	u.permissionsFromClarification = false
	u.approvalRedirectVisible = false
	u.setRoot(u.layout, true).SetFocus(u.input)
}
func (u *terminal) writePickerNotice(s string) {
	if u.pickerStatus != nil {
		u.pickerStatus.SetText(s)
	}
}
func (u *terminal) showMessage(title, message string, done func()) {
	modal := tv.NewModal().SetText(title + "\n" + message).AddButtons([]string{"OK"}).SetDoneFunc(func(int, string) { done() })
	u.setRoot(modal, true)
}

func (u *terminal) approvalEventsLoop() {
	for {
		select {
		case <-u.ctx.Done():
			return
		case event, ok := <-u.client.ApprovalEvents():
			if !ok {
				return
			}
			if event.Request != nil {
				request := *event.Request
				request.Requirements = append([]ui.ApprovalRequirement(nil), event.Request.Requirements...)
				u.queue(func() { u.showApproval(&request) })
			}
			if event.DismissedID != "" {
				u.queue(func() {
					u.dismissApproval(event.DismissedID)
				})
			}
		}
	}
}

func (u *terminal) clarificationEventsLoop() {
	for {
		select {
		case <-u.ctx.Done():
			return
		case event, ok := <-u.client.ClarificationEvents():
			if !ok {
				return
			}
			if event.Request != nil {
				request := *event.Request
				request.Options = append([]ui.SuggestedAnswer(nil), event.Request.Options...)
				u.queue(func() { u.showClarification(&request) })
			}
			if event.DismissedID != "" {
				u.queue(func() { u.dismissClarification(event.DismissedID) })
			}
		}
	}
}

func (u *terminal) dismissApproval(id string) {
	if id == "" {
		return
	}
	if u.approvalDismissed == nil {
		u.approvalDismissed = make(map[string]struct{})
	}
	u.approvalDismissed[id] = struct{}{}
	if u.approvalRequest == nil || u.approvalRequest.ID != id {
		return
	}
	u.approvalRequest = nil
	u.approvalRedirectVisible = false
	u.approvalRedirectDraftID = ""
	u.approvalRedirectDraft = ""
	if !u.permissionsVisible {
		u.returnToChat()
	} else {
		u.permissionsFromApproval = false
	}
}

func (u *terminal) activityLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	lastPlan := ""
	for {
		select {
		case <-u.ctx.Done():
			return
		case <-ticker.C:
			snapshot := u.client.Snapshot()
			activities := snapshot.ToolActivities
			scope := snapshot.ActiveRequestID
			if snapshot.Active {
				if scope != "" {
					requestID := scope
					u.queue(func() {
						for index := len(u.transcript) - 1; index >= 0; index-- {
							if !u.transcript[index].assistant && u.transcript[index].message && u.transcript[index].turnID == "" {
								u.transcript[index].turnID = requestID
								break
							}
						}
					})
				}
			} else if len(snapshot.Turns) > 0 {
				turn := snapshot.Turns[len(snapshot.Turns)-1]
				activities = turn.ToolActivities
				scope = turn.RequestID
			}
			planText := renderPlan(snapshot.Plan)
			if planText != lastPlan {
				lastPlan = planText
				plan := append([]ui.PlanStep(nil), snapshot.Plan...)
				u.queue(func() { u.updatePlanDisplay(plan) })
			}
			current := make(map[string]bool, len(activities))
			for _, activity := range activities {
				activityScope := activity.RequestID
				if activityScope == "" {
					activityScope = scope
				}
				if activityScope == "" {
					activityScope = "snapshot"
				}
				outputID := toolActivityOutputID(activityScope, activity.CallID)
				key := outputID + "\x00" + activity.Phase + "\x00" + activity.Outcome + "\x00" + activity.Message + fmt.Sprint(activity.Truncated)
				current[key] = true
				if u.activitySeen == nil {
					u.activitySeen = map[string]bool{}
				}
				if u.activitySeen[key] {
					continue
				}
				u.activitySeen[key] = true
				u.writeToolActivity(outputID, formatToolActivity(activity))
			}
			for key := range u.activitySeen {
				if !current[key] {
					delete(u.activitySeen, key)
				}
			}
		}
	}
}

func toolActivityOutputID(scope, callID string) string {
	return scope + "\x00" + callID
}

func formatToolActivity(activity ui.ToolActivity) string {
	line := fmt.Sprintf("\nTool %s · %s", safeTerminalText(activity.ToolID), safeTerminalText(activity.Phase))
	if activity.Outcome != "" {
		line += " · " + safeTerminalText(activity.Outcome)
	}
	if activity.Message != "" {
		line += " · " + safeTerminalText(activity.Message)
	}
	if activity.Truncated {
		line += " · result truncated"
	}
	return line + "\n"
}

func (u *terminal) showApproval(request *ui.ApprovalRequest) {
	if request == nil || u.closing.Load() {
		return
	}
	if _, dismissed := u.approvalDismissed[request.ID]; dismissed {
		return
	}
	u.approvalRequest = request
	u.permissionsVisible = false
	u.permissionsFromApproval = false
	u.permissionsFromClarification = false
	u.approvalRedirectVisible = false
	u.approvalGuard.Store(true)
	filesystemRead := isFilesystemReadApproval(request)
	var details strings.Builder
	fmt.Fprintf(&details, "Tool: %s\n%s\n\n", safeTerminalText(request.ToolID), safeTerminalText(request.ToolDescription))
	if filesystemRead && hasOutsideWorkingDirectoryNotice(request) {
		details.WriteString("NOTICE: This exact target is outside the working directory.\n\n")
	}
	details.WriteString("Requested requirements:\n")
	if request.Provider != "" || request.Model != "" || request.AuthProfile != "" {
		fmt.Fprintf(&details, "Provider destination: %s · model %s · authentication profile %s\n\n", safeTerminalText(request.Provider), safeTerminalText(request.Model), safeTerminalText(request.AuthProfile))
	}
	for i, item := range request.Requirements {
		fmt.Fprintf(&details, "%d. %s · %s\n   %s\n", i+1, safeTerminalText(item.Kind), safeTerminalText(item.Operation), safeTerminalText(item.Description))
		if item.ResourceKind == "filesystem" && item.Operation == "read" {
			fmt.Fprintf(&details, "   Exact target: %s\n", safeTerminalText(item.ResourceScope))
		} else if item.ResourceScope != "" {
			fmt.Fprintf(&details, "   Scope: %s %s\n", safeTerminalText(item.ResourceKind), safeTerminalText(item.ResourceScope))
		}
		if filesystemRead && item.Operation == "read" {
			details.WriteString("   Read permission includes returning retrieved data to the selected model.\n")
		}
	}
	view := tv.NewTextView().SetScrollable(true).SetWrap(true).SetWordWrap(false).SetDynamicColors(false).SetText(safeTerminalText(details.String()))
	viewTitle := " Review approval · scroll details "
	allowLabel, denyLabel := "Allow once · authorize this action", "Deny this action"
	if filesystemRead {
		viewTitle = " Review read approval · scroll details "
		allowLabel, denyLabel = "Allow once · share this exact file", "Deny this read"
	}
	view.SetBorder(true).SetTitle(viewTitle)
	actions := tv.NewList().ShowSecondaryText(false)
	addAction := func(label string, choice ui.ApprovalChoice) {
		actions.AddItem(tv.Escape(label), "", 0, func() { u.answerApproval(choice, "") })
	}
	addAction(allowLabel, ui.ApprovalOnce)
	if request.AllowConversation {
		addAction("Allow for conversation", ui.ApprovalConversation)
	}
	addAction(denyLabel, ui.ApprovalDeny)
	addAction("Cancel turn", ui.ApprovalCancel)
	actions.AddItem("Do something else · redirect the request", "", 0, func() { u.redirectApproval() })
	actions.AddItem("/permissions · inspect or revoke grants", "", 0, func() { u.openPermissions(true, false) })
	// Focus the safe cancellation choice if the user enters the action list.
	// Allow always requires an additional deliberate navigation step.
	cancelIndex := 2
	if request.AllowConversation {
		cancelIndex++
	}
	actions.SetCurrentItem(cancelIndex)
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab:
			u.app.SetFocus(actions)
			return nil
		}
		return event
	})
	actions.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab, tcell.KeyBacktab:
			u.app.SetFocus(view)
			return nil
		}
		return event
	})
	panel := tv.NewFlex().SetDirection(tv.FlexRow).AddItem(view, 0, 1, true).AddItem(actions, 7, 0, true)
	panel.SetBorder(true).SetTitle(" Tool approval · Tab to actions · Esc cancels turn ")
	overlay := tv.NewGrid().SetRows(-1, -5, -1).SetColumns(-1, -8, -1).AddItem(panel, 1, 1, 1, 1, 0, 0, true)
	pages := tv.NewPages().AddPage("chat", u.layout, true, true).AddPage("approval", overlay, true, true)
	u.setRoot(pages, true).SetFocus(view)
}

func isFilesystemReadApproval(request *ui.ApprovalRequest) bool {
	if request == nil || request.ToolID != "read_file" {
		return false
	}
	for _, requirement := range request.Requirements {
		if requirement.ResourceKind == "filesystem" && requirement.Operation == "read" {
			return true
		}
	}
	return false
}

func hasOutsideWorkingDirectoryNotice(request *ui.ApprovalRequest) bool {
	for _, requirement := range request.Requirements {
		if strings.Contains(requirement.Description, "outside the working directory") {
			return true
		}
	}
	return false
}

func (u *terminal) answerApproval(choice ui.ApprovalChoice, redirect string) {
	request := u.approvalRequest
	if request == nil {
		return
	}
	if u.approvalDismissed == nil {
		u.approvalDismissed = make(map[string]struct{})
	}
	u.approvalDismissed[request.ID] = struct{}{}
	err := u.client.RespondApproval(ui.ApprovalResponse{ID: request.ID, Choice: choice, RedirectText: redirect})
	if err != nil {
		u.writeAsync("Approval is no longer current; no permission was granted.\n")
	}
	u.approvalRequest = nil
	u.approvalRedirectVisible = false
	u.approvalRedirectDraftID = ""
	u.approvalRedirectDraft = ""
	u.returnToChat()
}

func (u *terminal) showClarification(request *ui.ClarificationRequest) {
	if request == nil || u.closing.Load() {
		return
	}
	if u.clarificationDraftID != request.ID {
		u.clarificationDraftID = request.ID
		u.clarificationDraft = ""
	}
	u.clarificationRequest = request
	u.permissionsVisible = false
	u.permissionsFromClarification = false
	u.clarificationGuard.Store(true)
	question := tv.NewTextView().SetScrollable(true).SetDynamicColors(false).SetText(safeTerminalText("Your answer will be sent to the selected model.\n\n" + request.Question))
	question.SetBorder(true).SetTitle(" Question · Shift+Tab to review; arrows/PgUp/PgDn/Home/End scroll; Tab returns ")
	u.clarificationStatus = tv.NewTextView().SetDynamicColors(false)
	answer := newComposerInput()
	answer.SetLabel("Your answer: ")
	answer.SetText(u.clarificationDraft)
	u.clarificationAnswer = answer
	answer.SetChangedFunc(func(text string) {
		if u.clarificationRequest != nil && u.clarificationRequest.ID == request.ID {
			u.clarificationDraftID = request.ID
			u.clarificationDraft = text
		}
	})
	options := tv.NewList().ShowSecondaryText(true)
	for _, option := range request.Options {
		selected := option
		options.AddItem(tv.Escape(safeTerminalText(selected.Label)), tv.Escape(safeTerminalText(selected.Description)), 0, func() {
			u.answerClarification(ui.ClarificationAnswer, selected.Label)
		})
	}
	form := tv.NewForm().SetButtonsAlign(tv.AlignCenter)
	form.AddButton("Submit answer", func() { u.answerClarification(ui.ClarificationAnswer, answer.GetText()) })
	form.AddButton("Decline", func() { u.answerClarification(ui.ClarificationDecline, "") })
	form.AddButton("Cancel turn", func() { u.answerClarification(ui.ClarificationCancel, "") })
	form.AddButton("/permissions", func() { u.openPermissions(false, true) })
	answer.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			if options.GetItemCount() > 0 {
				u.app.SetFocus(options)
			} else {
				u.app.SetFocus(form)
			}
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(question)
			return nil
		}
		return event
	})
	question.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(answer)
			return nil
		}
		return event
	})
	options.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(form)
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(answer)
			return nil
		}
		return event
	})
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab {
			if options.GetItemCount() > 0 {
				u.app.SetFocus(options)
			} else {
				u.app.SetFocus(answer)
			}
			return nil
		}
		return event
	})
	layout := tv.NewFlex().SetDirection(tv.FlexRow).AddItem(question, 5, 0, false).AddItem(answer, 4, 0, true)
	if len(request.Options) > 0 {
		layout.AddItem(options, min(len(request.Options)+2, 6), 0, true)
	}
	layout.AddItem(u.clarificationStatus, 1, 0, false).AddItem(form, 3, 0, false)
	layout.SetBorder(true).SetTitle(" User input · Escape cancels the entire turn ")
	u.setRoot(layout, true).SetFocus(answer)
}

func (u *terminal) answerClarification(choice ui.ClarificationChoice, answer string) {
	request := u.clarificationRequest
	if request == nil {
		return
	}
	if choice == ui.ClarificationAnswer && len(answer) > request.MaxAnswerBytes {
		if u.clarificationStatus != nil {
			u.clarificationStatus.SetText(fmt.Sprintf("Answer is too long; the limit is %d UTF-8 bytes.", request.MaxAnswerBytes))
		}
		return
	}
	err := u.client.RespondClarification(ui.ClarificationResponse{ID: request.ID, ConversationID: request.ConversationID, Choice: choice, Answer: answer})
	if err != nil {
		if u.clarificationStatus != nil {
			u.clarificationStatus.SetText("Clarification is no longer current; no answer was sent.")
		}
		return
	}
	u.clarificationRequest = nil
	u.clarificationStatus = nil
	u.clarificationAnswer = nil
	u.clarificationDraftID = ""
	u.clarificationDraft = ""
	u.returnToChat()
}

func (u *terminal) dismissClarification(id string) {
	if u.clarificationRequest == nil || u.clarificationRequest.ID != id {
		return
	}
	u.clarificationRequest = nil
	u.clarificationAnswer = nil
	u.clarificationDraftID = ""
	u.clarificationDraft = ""
	if !u.permissionsVisible {
		u.returnToChat()
	} else {
		u.permissionsFromClarification = false
	}
}

func (u *terminal) redirectApproval() {
	request := u.approvalRequest
	if request == nil || u.closing.Load() {
		return
	}
	if u.approvalRedirectDraftID != request.ID {
		u.approvalRedirectDraftID = request.ID
		u.approvalRedirectDraft = ""
	}
	form := tv.NewForm().AddInputField("Instruction for replanning: ", u.approvalRedirectDraft, 40, nil, nil)
	field := form.GetFormItem(0).(*tv.InputField)
	field.SetChangedFunc(func(text string) {
		if u.approvalRequest != nil && u.approvalRequest.ID == request.ID {
			u.approvalRedirectDraftID = request.ID
			u.approvalRedirectDraft = text
		}
	})
	form.AddButton("Send instruction", func() {
		if u.approvalRequest == nil || u.approvalRequest.ID != request.ID {
			return
		}
		instruction := strings.TrimSpace(field.GetText())
		if instruction != "" {
			u.answerApproval(ui.ApprovalRedirect, instruction)
		}
	})
	form.AddButton("Back", func() { u.returnToApproval(request.ID) })
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			u.approvalRedirectDraft = field.GetText()
			u.returnToApproval(request.ID)
			return nil
		}
		return event
	})
	form.SetBorder(true).SetTitle(" Original tool call will be rejected; replacement is checked again ")
	u.approvalRedirectVisible = true
	u.setRoot(form, true).SetFocus(form)
}

func (u *terminal) returnToApproval(id string) {
	request := u.approvalRequest
	if request == nil || request.ID != id {
		u.returnToChat()
		return
	}
	u.showApproval(request)
}

func (u *terminal) openPermissions(fromApproval, fromClarification bool) {
	u.permissionsFromApproval = fromApproval
	u.permissionsFromClarification = fromClarification
	u.permissionsVisible = true
	u.permissionsLoadGeneration++
	generation := u.permissionsLoadGeneration
	u.launch(func() {
		grants, err := u.client.Permissions(u.ctx)
		u.queue(func() {
			if generation != u.permissionsLoadGeneration || !u.permissionsVisible {
				return
			}
			if err != nil {
				u.showMessage("Tool permissions", safeTerminalText(err.Error()), func() { u.returnPermissionView() })
				return
			}
			u.permissionGrants = grants
			u.showPermissions()
		})
	})
}
func (u *terminal) returnPermissionView() {
	u.permissionsLoadGeneration++
	u.permissionsVisible = false
	if u.permissionsFromApproval && u.approvalRequest != nil {
		u.permissionsFromApproval = false
		u.showApproval(u.approvalRequest)
	} else if u.permissionsFromClarification && u.clarificationRequest != nil {
		u.permissionsFromClarification = false
		u.showClarification(u.clarificationRequest)
	} else {
		u.permissionsFromApproval = false
		u.permissionsFromClarification = false
		u.returnToChat()
	}
}
func (u *terminal) showPermissions() {
	u.permissionsVisible = true
	details := tv.NewTextView().SetScrollable(true).SetDynamicColors(false)
	details.SetBorder(true).SetTitle(" Selected grant · full scope and origin ")
	list := tv.NewList().ShowSecondaryText(true)
	if len(u.permissionGrants) == 0 {
		list.AddItem("No tool grants", "Grants are temporary and limited to this conversation.", 0, nil)
	}
	for _, grant := range u.permissionGrants {
		g := grant
		summary := fmt.Sprintf("%s · %s · %s", safeTerminalText(g.Action), safeTerminalText(g.Operation), safeTerminalText(g.Lifetime))
		list.AddItem(tv.Escape(safeTerminalText(g.ToolID)+" · "+safeTerminalText(g.ID)), tv.Escape(summary), 'r', func() {
			generation := u.permissionsLoadGeneration
			u.launch(func() {
				err := u.client.RevokePermission(u.ctx, g.ID)
				grants, readErr := u.client.Permissions(u.ctx)
				u.queue(func() {
					if generation != u.permissionsLoadGeneration || !u.permissionsVisible {
						return
					}
					if err != nil && !errors.Is(err, context.Canceled) {
						u.write("Grant is already revoked or unavailable.\n")
					}
					if readErr == nil {
						u.permissionGrants = grants
					}
					u.showPermissions()
				})
			})
		})
	}
	showDetails := func(index int) {
		if index < 0 || index >= len(u.permissionGrants) {
			details.SetText("No tool grants. Grants are temporary and limited to this conversation.")
			return
		}
		grant := u.permissionGrants[index]
		scope := grant.ResourceKind + " " + grant.ResourceScope
		if scope == " " {
			scope = "no resource scope"
		}
		details.SetText(safeTerminalText(fmt.Sprintf("Grant ID: %s\nTool: %s\nAction: %s\nResource scope: %s\nOperation: %s\nLifetime: %s\nTrusted origin: %s\n", grant.ID, grant.ToolID, grant.Action, scope, grant.Operation, grant.Lifetime, grant.Origin)))
	}
	list.SetChangedFunc(func(index int, _ string, _ string, _ rune) { showDetails(index) })
	showDetails(0)
	form := tv.NewForm().AddButton("Clear all", func() {
		generation := u.permissionsLoadGeneration
		u.launch(func() {
			count, err := u.client.ClearPermissions(u.ctx)
			grants, _ := u.client.Permissions(u.ctx)
			u.queue(func() {
				if generation != u.permissionsLoadGeneration || !u.permissionsVisible {
					return
				}
				if err == nil {
					u.write(fmt.Sprintf("Cleared %d conversation tool grant(s).\n", count))
				}
				u.permissionGrants = grants
				u.showPermissions()
			})
		})
	}).AddButton("Back", func() { u.returnPermissionView() })
	list.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyTab {
			u.app.SetFocus(details)
			return nil
		}
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(form)
			return nil
		}
		if event.Key() == tcell.KeyEscape {
			u.returnPermissionView()
			return nil
		}
		if event.Key() == tcell.KeyEnter && len(u.permissionGrants) > 0 {
			idx := list.GetCurrentItem()
			if idx >= 0 && idx < len(u.permissionGrants) {
				grant := u.permissionGrants[idx]
				u.launch(func() {
					err := u.client.RevokePermission(u.ctx, grant.ID)
					grants, _ := u.client.Permissions(u.ctx)
					u.queue(func() {
						if err != nil {
							u.write("Grant is already revoked or unavailable.\n")
						}
						u.permissionGrants = grants
						u.showPermissions()
					})
				})
				return nil
			}
		}
		return event
	})
	details.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyTab:
			u.app.SetFocus(form)
			return nil
		case tcell.KeyBacktab:
			u.app.SetFocus(list)
			return nil
		case tcell.KeyEscape:
			u.returnPermissionView()
			return nil
		}
		return event
	})
	form.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyBacktab {
			u.app.SetFocus(details)
			return nil
		}
		return event
	})
	layout := tv.NewFlex().SetDirection(tv.FlexRow).AddItem(list, 8, 0, true).AddItem(details, 0, 1, false).AddItem(form, 3, 0, false)
	layout.SetBorder(true).SetTitle(" /permissions · revoking prevents future dispatch only ")
	u.setRoot(layout, true).SetFocus(list)
}

func safeTerminalText(text string) string {
	var out strings.Builder
	for _, r := range text {
		if r == '\n' || r == '\t' {
			out.WriteRune(r)
		} else if r < 0x20 || r == 0x7f {
			fmt.Fprintf(&out, "\\x%02x", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}
func profileID(providerID, label string, profiles []ui.Profile) string {
	slug := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(label), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "profile"
	}
	base := providerID + "-" + slug
	maxSlug := 64 - len(providerID) - 1
	if len(slug) > maxSlug {
		slug = strings.Trim(slug[:maxSlug], "-")
	}
	base = providerID + "-" + slug
	used := map[string]bool{}
	for _, p := range profiles {
		used[p.ID] = true
	}
	id := base
	for i := 2; used[id]; i++ {
		suffix := fmt.Sprintf("-%d", i)
		prefix := base
		if len(prefix)+len(suffix) > 64 {
			prefix = prefix[:64-len(suffix)]
		}
		id = prefix + suffix
	}
	return id
}

func outcomeStatus(turn ui.Turn, err error) string {
	diagnostic := ""
	if turn.Outcome == modelprovider.OutcomeUnsupported && modelprovider.SafeDiagnosticCode(turn.DiagnosticCode) {
		diagnostic = " (diagnostic: " + string(turn.DiagnosticCode) + ")"
	}
	if turn.Message != "" {
		return fmt.Sprintf("Request %s%s: %s. This response was not added to follow-up context.\n", turn.Outcome, diagnostic, turn.Message)
	}
	if err != nil {
		message := turn.Message
		if message == "" {
			message = "request failed"
		}
		return fmt.Sprintf("Request %s: %s. This response was not added to follow-up context.\n", turn.Outcome, message)
	}
	switch turn.Outcome {
	case modelprovider.OutcomeCompleted:
		return "Response completed and added to follow-up context.\n"
	case modelprovider.OutcomeRefused:
		return "Provider refusal; response added to follow-up context.\n"
	case modelprovider.OutcomeTruncated:
		return "Response truncated; it was not added to follow-up context.\n"
	case modelprovider.OutcomeInterrupted:
		return "Response interrupted; it was not added to follow-up context.\n"
	case modelprovider.OutcomeUnsupported:
		return "Provider response unsupported" + diagnostic + "; it was not added to follow-up context.\n"
	case modelprovider.OutcomeAuthentication:
		return "Provider rejected the credential; response was not added to follow-up context.\n"
	case modelprovider.OutcomePermission:
		return "Provider denied permission; response was not added to follow-up context.\n"
	case modelprovider.OutcomeRateLimited:
		return "Provider rate limited the request; response was not added to follow-up context.\n"
	case modelprovider.OutcomeNetwork:
		return "Provider network request failed; response was not added to follow-up context.\n"
	case modelprovider.OutcomeService:
		return "Provider service failed; response was not added to follow-up context.\n"
	default:
		return "Provider returned no recognized outcome; response was not added to follow-up context.\n"
	}
}

func failureText(out modelprovider.Outcome) string {
	switch out {
	case modelprovider.OutcomeAuthentication:
		return "credential rejected"
	case modelprovider.OutcomePermission:
		return "insufficient permission"
	case modelprovider.OutcomeRateLimited:
		return "rate limited"
	case modelprovider.OutcomeNetwork:
		return "network failure"
	default:
		return "discovery failed"
	}
}

var _ ui.Plugin = Plugin{}
