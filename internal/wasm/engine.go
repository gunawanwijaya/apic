package wasm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/gunawanwijaya/apic/internal/depgraph"
	"github.com/gunawanwijaya/apic/internal/openapi"
	"github.com/gunawanwijaya/apic/internal/wsdl"
	"github.com/gunawanwijaya/apic/internal/yaml"
)

const (
	ABIVersion      = 2
	MaxFrameBytes   = 64 << 20
	maxSessions     = 4
	maxResumeRounds = 64
	maxSessionRefs  = 256
)

const (
	OpABIVersion uint32 = 0
	OpNormalize  uint32 = 1
	OpResume     uint32 = 2
	OpDiff       uint32 = 3
	OpClear      uint32 = 4
)

var errNeedRef = depgraph.ErrPending

// ABIError matches the cross-repo ABI v2 structured error object.
type ABIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Path    string `json:"path,omitempty"`
	Line    int    `json:"line,omitempty"`
	Col     int    `json:"col,omitempty"`
}

type envelope struct {
	Data   any        `json:"data,omitempty"`
	Errors []ABIError `json:"errors,omitempty"`
}

type versionData struct {
	ABI           int      `json:"abi"`
	Version       string   `json:"version"`
	Target        string   `json:"target"`
	Formats       []string `json:"formats"`
	MaxFrameBytes int      `json:"max_frame_bytes"`
}

// NormalizeRequest is the JSON payload for OpNormalize.
type NormalizeRequest struct {
	Input           string            `json:"input"`
	Target          string            `json:"target,omitempty"`
	BaseRef         string            `json:"base_ref,omitempty"`
	Files           map[string]string `json:"files,omitempty"`
	Filter          []string          `json:"filter,omitempty"`
	IncludeWebhooks *bool             `json:"include_webhooks,omitempty"`
	Partial         bool              `json:"partial,omitempty"`
}

// ResumeRequest is the JSON payload for OpResume.
type ResumeRequest struct {
	Session  string            `json:"session"`
	Resolved map[string]string `json:"resolved,omitempty"`
	Failed   map[string]string `json:"failed,omitempty"`
}

type normalizeData struct {
	Status       string           `json:"status"`
	Session      string           `json:"session,omitempty"`
	Refs         []string         `json:"refs,omitempty"`
	SourceFormat string           `json:"source_format,omitempty"`
	Target       string           `json:"target,omitempty"`
	Spec         json.RawMessage  `json:"spec,omitempty"`
	Partial      bool             `json:"partial,omitempty"`
	Graph        *depgraph.Report `json:"graph,omitempty"`
	Warnings     []string         `json:"warnings,omitempty"`
}

// DiffRequest is the JSON payload for OpDiff.
type DiffRequest struct {
	Base string `json:"base"`
	Head string `json:"head"`
}

type diffData struct {
	OldVersion    string           `json:"old_version,omitempty"`
	NewVersion    string           `json:"new_version,omitempty"`
	BreakingCount int              `json:"breaking_count"`
	HasBreaking   bool             `json:"has_breaking"`
	Changes       []openapi.Change `json:"changes"`
	Text          string           `json:"text"`
}

// ClearRequest is the optional JSON payload for OpClear.
type ClearRequest struct {
	Session string `json:"session,omitempty"`
}

type clearData struct {
	Cleared int `json:"cleared"`
	Active  int `json:"active"`
}

type normSession struct {
	id              string
	rootJSON        []byte
	sourceFormat    string
	target          string
	baseRef         string
	filter          []string
	includeWebhooks bool
	partial         bool
	resolved        map[string][]byte
	failed          map[string]string
	rounds          int
}

// Engine executes ABI v2 opcodes over UTF-8 JSON payloads with bounded coroutine sessions.
type Engine struct {
	version      string
	nextID       uint64
	sessions     map[string]*normSession
	sessionOrder []string
}

// NewEngine constructs a stateful ABI v2 dispatcher.
func NewEngine(version string) *Engine {
	v := strings.TrimSpace(version)
	if v == "" {
		v = "dev"
	}
	return &Engine{
		version:  v,
		sessions: make(map[string]*normSession),
	}
}

// ErrorEnvelope formats a single ABI v2 error envelope.
func ErrorEnvelope(code, msg string) []byte {
	return marshalEnvelope(envelope{
		Errors: []ABIError{{Code: code, Message: msg}},
	})
}

// Call dispatches a single ABI v2 opcode and always returns a UTF-8 JSON envelope.
func (e *Engine) Call(opcode uint32, input []byte) []byte {
	switch opcode {
	case OpABIVersion:
		return marshalEnvelope(envelope{
			Data: versionData{
				ABI:           ABIVersion,
				Version:       e.version,
				Target:        openapi.Version32,
				Formats:       []string{"openapi@3.2", "openapi@3.1", "openapi@3.0", "swagger@2.0", "wsdl@1.1", "xsd@1.0"},
				MaxFrameBytes: MaxFrameBytes,
			},
		})
	case OpNormalize:
		return e.handleNormalize(input)
	case OpResume:
		return e.handleResume(input)
	case OpDiff:
		return e.handleDiff(input)
	case OpClear:
		return e.handleClear(input)
	default:
		return ErrorEnvelope("E_UNKNOWN_OPCODE", fmt.Sprintf("unknown opcode %d", opcode))
	}
}

func (e *Engine) handleNormalize(input []byte) []byte {
	var req NormalizeRequest
	if err := json.Unmarshal(input, &req); err != nil {
		return ErrorEnvelope("E_INVALID_INPUT", fmt.Sprintf("decode normalize request: %v", err))
	}
	if strings.TrimSpace(req.Input) == "" {
		return ErrorEnvelope("E_INVALID_INPUT", "missing required field 'input'")
	}

	var rootBytes []byte
	var srcFmt string
	if wsdl.IsXML([]byte(req.Input)) {
		rootBytes = []byte(req.Input)
		srcFmt = wsdl.DetectFormat(rootBytes)
	} else {
		rootJSON, err := yaml.ToJSON([]byte(req.Input))
		if err != nil {
			return ErrorEnvelope("E_PARSE_FAILED", fmt.Sprintf("decode spec: %v", err))
		}
		rootBytes = rootJSON
		srcFmt = detectSourceFormat(rootJSON)
	}

	includeWebhooks := true
	if req.IncludeWebhooks != nil {
		includeWebhooks = *req.IncludeWebhooks
	}

	sess := &normSession{
		rootJSON:        rootBytes,
		sourceFormat:    srcFmt,
		target:          strings.TrimSpace(req.Target),
		baseRef:         strings.TrimSpace(req.BaseRef),
		filter:          append([]string(nil), req.Filter...),
		includeWebhooks: includeWebhooks,
		partial:         req.Partial,
		resolved:        normalizePreloadMap(req.Files),
		failed:          make(map[string]string),
	}
	return e.runSession(sess)
}

func (e *Engine) handleResume(input []byte) []byte {
	var req ResumeRequest
	if err := json.Unmarshal(input, &req); err != nil {
		return ErrorEnvelope("E_INVALID_INPUT", fmt.Sprintf("decode resume request: %v", err))
	}
	id := strings.TrimSpace(req.Session)
	sess, ok := e.sessions[id]
	if !ok {
		return ErrorEnvelope("E_SESSION_NOT_FOUND", fmt.Sprintf("unknown session %q", id))
	}

	for ref, body := range req.Resolved {
		sess.resolved[ref] = []byte(body)
		delete(sess.failed, ref)
	}
	for ref, reason := range req.Failed {
		if strings.TrimSpace(reason) == "" {
			reason = "resolver failed"
		}
		sess.failed[ref] = reason
	}
	if len(sess.resolved)+len(sess.failed) > maxSessionRefs {
		e.deleteSession(id)
		return ErrorEnvelope("E_TOO_MANY_REFS", fmt.Sprintf("session exceeded %d external refs", maxSessionRefs))
	}
	return e.runSession(sess)
}

func (e *Engine) runSession(sess *normSession) []byte {
	var missingRef string
	opts := openapi.UpgradeOptions{
		Target:  sess.target,
		BaseRef: sess.baseRef,
		Partial: sess.partial,
		Resolver: func(_ context.Context, target string) ([]byte, error) {
			if body, ok := sess.resolved[target]; ok {
				return body, nil
			}
			if reason, ok := sess.failed[target]; ok {
				return nil, errors.New(reason)
			}
			if missingRef == "" {
				missingRef = target
			}
			return nil, errNeedRef
		},
	}

	result, err := openapi.UpgradeBytesWithReport(sess.rootJSON, opts)
	upgraded := result.Spec
	if err != nil {
		if errors.Is(err, errNeedRef) && missingRef != "" {
			sess.rounds++
			if sess.rounds > maxResumeRounds {
				e.deleteSession(sess.id)
				return ErrorEnvelope("E_MAX_ROUNDS", fmt.Sprintf("exceeded %d resolver rounds", maxResumeRounds))
			}
			if sess.id == "" {
				e.storeSession(sess)
			}
			return marshalEnvelope(envelope{
				Data: normalizeData{
					Status:  "need",
					Session: sess.id,
					Refs:    []string{missingRef},
				},
			})
		}
		e.deleteSession(sess.id)
		return ErrorEnvelope("E_NORMALIZE_FAILED", err.Error())
	}

	if len(sess.filter) > 0 {
		var doc openapi.Document
		if err := json.Unmarshal(upgraded, &doc); err != nil {
			e.deleteSession(sess.id)
			return ErrorEnvelope("E_NORMALIZE_FAILED", fmt.Sprintf("decode upgraded doc for filter: %v", err))
		}
		filtered, err := openapi.Filter(&doc, sess.filter, sess.includeWebhooks)
		if err != nil {
			e.deleteSession(sess.id)
			return ErrorEnvelope("E_FILTER_FAILED", err.Error())
		}
		upgraded, err = json.Marshal(filtered)
		if err != nil {
			e.deleteSession(sess.id)
			return ErrorEnvelope("E_NORMALIZE_FAILED", fmt.Sprintf("marshal filtered doc: %v", err))
		}
	}

	e.deleteSession(sess.id)
	targetVer := openapi.Version32
	if strings.HasPrefix(sess.target, "3.1") || strings.EqualFold(sess.target, "openapi@3.1") {
		targetVer = openapi.Version31
	}

	return marshalEnvelope(envelope{
		Data: normalizeData{
			Status:       "done",
			SourceFormat: sess.sourceFormat,
			Target:       targetVer,
			Spec:         json.RawMessage(upgraded),
			Partial:      result.Graph != nil,
			Graph:        result.Graph,
			Warnings:     []string{},
		},
	})
}

func (e *Engine) handleDiff(input []byte) []byte {
	var req DiffRequest
	if err := json.Unmarshal(input, &req); err != nil {
		return ErrorEnvelope("E_INVALID_INPUT", fmt.Sprintf("decode diff request: %v", err))
	}
	if strings.TrimSpace(req.Base) == "" || strings.TrimSpace(req.Head) == "" {
		return ErrorEnvelope("E_INVALID_INPUT", "diff requires non-empty 'base' and 'head'")
	}

	oldDoc, err := openapi.ParseAndUpgrade([]byte(req.Base), openapi.UpgradeOptions{})
	if err != nil {
		return ErrorEnvelope("E_DIFF_BASE_FAILED", err.Error())
	}
	newDoc, err := openapi.ParseAndUpgrade([]byte(req.Head), openapi.UpgradeOptions{})
	if err != nil {
		return ErrorEnvelope("E_DIFF_HEAD_FAILED", err.Error())
	}

	rep := openapi.Diff(oldDoc, newDoc)
	changes := rep.Changes
	if changes == nil {
		changes = []openapi.Change{}
	}
	return marshalEnvelope(envelope{
		Data: diffData{
			OldVersion:    rep.OldVersion,
			NewVersion:    rep.NewVersion,
			BreakingCount: rep.BreakingCount(),
			HasBreaking:   rep.HasBreaking(),
			Changes:       changes,
			Text:          rep.String(),
		},
	})
}

func (e *Engine) handleClear(input []byte) []byte {
	var req ClearRequest
	if len(strings.TrimSpace(string(input))) > 0 {
		if err := json.Unmarshal(input, &req); err != nil {
			return ErrorEnvelope("E_INVALID_INPUT", fmt.Sprintf("decode clear request: %v", err))
		}
	}
	cleared := 0
	id := strings.TrimSpace(req.Session)
	if id != "" {
		if _, ok := e.sessions[id]; ok {
			e.deleteSession(id)
			cleared = 1
		}
	} else {
		cleared = len(e.sessions)
		clear(e.sessions)
		e.sessionOrder = nil
	}
	return marshalEnvelope(envelope{
		Data: clearData{
			Cleared: cleared,
			Active:  len(e.sessions),
		},
	})
}

func (e *Engine) storeSession(sess *normSession) {
	if len(e.sessions) >= maxSessions && len(e.sessionOrder) > 0 {
		evict := e.sessionOrder[0]
		e.deleteSession(evict)
	}
	e.nextID++
	sess.id = fmt.Sprintf("s%d", e.nextID)
	e.sessions[sess.id] = sess
	e.sessionOrder = append(e.sessionOrder, sess.id)
}

func (e *Engine) deleteSession(id string) {
	if id == "" {
		return
	}
	if _, ok := e.sessions[id]; !ok {
		return
	}
	delete(e.sessions, id)
	for i, s := range e.sessionOrder {
		if s == id {
			e.sessionOrder = append(e.sessionOrder[:i], e.sessionOrder[i+1:]...)
			break
		}
	}
}

func detectSourceFormat(jsonBytes []byte) string {
	var hdr struct {
		Swagger string `json:"swagger"`
		OpenAPI string `json:"openapi"`
	}
	if err := json.Unmarshal(jsonBytes, &hdr); err != nil {
		return "unknown"
	}
	swag := strings.TrimSpace(hdr.Swagger)
	oas := strings.TrimSpace(hdr.OpenAPI)
	switch {
	case strings.HasPrefix(swag, "2."):
		return "swagger@2.0"
	case strings.HasPrefix(oas, "3.2"):
		return "openapi@3.2"
	case strings.HasPrefix(oas, "3.1"):
		return "openapi@3.1"
	case strings.HasPrefix(oas, "3.0"):
		return "openapi@3.0"
	default:
		return "unknown"
	}
}

func normalizePreloadMap(in map[string]string) map[string][]byte {
	out := make(map[string][]byte, len(in))
	for k, v := range in {
		raw := strings.TrimSpace(k)
		if raw == "" {
			continue
		}
		if strings.Contains(raw, "://") {
			out[raw] = []byte(v)
			continue
		}
		cleaned := path.Clean(strings.ReplaceAll(raw, "\\", "/"))
		cleaned = strings.TrimPrefix(cleaned, "./")
		if cleaned == "" || cleaned == "." {
			continue
		}
		out[cleaned] = []byte(v)
	}
	return out
}

func marshalEnvelope(env envelope) []byte {
	raw, err := json.Marshal(env)
	if err != nil {
		return []byte(`{"errors":[{"code":"E_INTERNAL","message":"failed to encode JSON envelope"}]}`)
	}
	return raw
}
