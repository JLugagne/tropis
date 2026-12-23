// Package stdio implements the Language Server Protocol JSON-RPC 2.0 transport
// on standard input and output with Content-Length framing.
package stdio

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/JLugagne/tropis/internal/lsp/domain"
	"github.com/JLugagne/tropis/internal/lsp/domain/usecases/lspuc"
)

const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602

	maxMessageSize    = 32 << 20
	maxHeaderLineSize = 8192
)

type server struct {
	session          lspuc.Session
	out              io.Writer
	errw             io.Writer
	shutdownReceived bool
}

// Serve runs the LSP message loop and returns the process exit code.
// @implements(LSP-SRV-001#13ef770d)
func Serve(ctx context.Context, session lspuc.Session, in io.Reader, out, errw io.Writer) int {
	s := &server{session: session, out: out, errw: errw}
	return s.run(ctx, in)
}

func (s *server) logf(format string, args ...any) {
	if s.errw == nil {
		return
	}
	_, _ = fmt.Fprintf(s.errw, "tropis lsp: "+format+"\n", args...)
}

type incomingMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
}

type successResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result"`
}

type errorResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Error   rpcError        `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type notification struct {
	JSONRPC string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type serverRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

var (
	errSkipFrame     = errors.New("skip frame")
	errFrameTooLarge = errors.New("frame too large")
)

func (s *server) run(ctx context.Context, in io.Reader) int {
	reader := bufio.NewReader(in)
	for {
		if err := ctx.Err(); err != nil {
			return 0
		}
		body, err := readFrame(reader)
		if err != nil {
			switch {
			case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
				return 0
			case errors.Is(err, errSkipFrame):
				s.logf("skipping malformed frame: %v", err)
				continue
			default:
				s.logf("read error: %v", err)
				return 1
			}
		}
		code, done, err := s.handleMessage(ctx, body)
		if err != nil {
			s.logf("write error: %v", err)
			return 1
		}
		if done {
			return code
		}
	}
}

func readFrame(reader *bufio.Reader) ([]byte, error) {
	contentLength := -1
	for {
		line, tooLong, err := readHeaderLine(reader)
		if err != nil {
			return nil, err
		}
		if tooLong {
			if drainErr := drainHeaders(reader); drainErr != nil {
				return nil, drainErr
			}
			return nil, fmt.Errorf("%w: header line exceeds %d bytes", errSkipFrame, maxHeaderLineSize)
		}
		trimmed := strings.TrimRight(line, "\r\n")
		if trimmed == "" {
			if contentLength >= 0 {
				break
			}
			continue
		}
		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			continue
		}
		name := strings.TrimSpace(trimmed[:colon])
		value := strings.TrimSpace(trimmed[colon+1:])
		if !strings.EqualFold(name, "Content-Length") {
			continue
		}
		n, parseErr := strconv.Atoi(value)
		if parseErr != nil || n < 0 {
			// Drain the rest of the frame header so the next message aligns.
			if drainErr := drainHeaders(reader); drainErr != nil {
				return nil, drainErr
			}
			return nil, fmt.Errorf("%w: invalid Content-Length %q", errSkipFrame, value)
		}
		if n > maxMessageSize {
			return nil, fmt.Errorf("%w: Content-Length %d exceeds limit %d", errFrameTooLarge, n, maxMessageSize)
		}
		contentLength = n
	}
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	return body, nil
}

// readHeaderLine reads one header line with a bounded buffer. It consumes an
// oversized line and reports tooLong so the caller can skip the frame without
// keeping the line in memory.
func readHeaderLine(reader *bufio.Reader) (line string, tooLong bool, err error) {
	var b strings.Builder
	for {
		frag, readErr := reader.ReadSlice('\n')
		if !tooLong {
			if b.Len()+len(frag) > maxHeaderLineSize {
				tooLong = true
				b.Reset()
			} else {
				b.Write(frag)
			}
		}
		if errors.Is(readErr, bufio.ErrBufferFull) {
			continue
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				return "", false, io.EOF
			}
			return "", false, readErr
		}
		if tooLong {
			return "", true, nil
		}
		return b.String(), false, nil
	}
}

func drainHeaders(reader *bufio.Reader) error {
	for {
		line, tooLong, err := readHeaderLine(reader)
		if err != nil {
			return err
		}
		if !tooLong && strings.TrimRight(line, "\r\n") == "" {
			return nil
		}
	}
}

func (s *server) handleMessage(ctx context.Context, body []byte) (int, bool, error) {
	if !json.Valid(body) {
		return 0, false, s.sendError(json.RawMessage("null"), codeParseError, "Parse error")
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return 0, false, s.sendError(json.RawMessage("null"), codeInvalidRequest, "Invalid Request")
	}
	var msg incomingMessage
	if err := json.Unmarshal(body, &msg); err != nil {
		var idOnly struct {
			ID json.RawMessage `json:"id"`
		}
		_ = json.Unmarshal(body, &idOnly)
		return 0, false, s.sendError(idOnly.ID, codeInvalidRequest, "Invalid Request")
	}
	if msg.JSONRPC != "2.0" {
		return 0, false, s.sendError(msg.ID, codeInvalidRequest, "Invalid Request")
	}
	hasID := len(msg.ID) > 0
	if msg.Method == "" {
		if hasID && (len(msg.Result) > 0 || len(msg.Error) > 0) {
			// A response to a server-to-client request.
			return 0, false, nil
		}
		return 0, false, s.sendError(msg.ID, codeInvalidRequest, "Invalid Request")
	}
	switch msg.Method {
	case "initialize":
		var params domain.InitializeParams
		if len(msg.Params) > 0 {
			if err := json.Unmarshal(msg.Params, &params); err != nil {
				if hasID {
					return 0, false, s.sendError(msg.ID, codeInvalidParams, "Invalid params")
				}
				return 0, false, nil
			}
		}
		result := s.session.Initialize(params)
		if hasID {
			return 0, false, s.sendResult(msg.ID, result)
		}
		return 0, false, nil
	case "initialized":
		registration := s.session.Initialized(ctx)
		if registration != nil {
			return 0, false, s.sendServerRequest("tropis-register-watchers", "client/registerCapability", registration)
		}
		return 0, false, nil
	case "shutdown":
		s.shutdownReceived = true
		if hasID {
			return 0, false, s.sendResult(msg.ID, nil)
		}
		return 0, false, nil
	case "exit":
		if s.shutdownReceived {
			return 0, true, nil
		}
		return 1, true, nil
	case "textDocument/hover":
		var params domain.HoverParams
		if err := decodeParams(msg.Params, &params); err != nil {
			if hasID {
				return 0, false, s.sendError(msg.ID, codeInvalidParams, "Invalid params")
			}
			return 0, false, nil
		}
		result := s.session.Hover(ctx, params)
		if hasID {
			return 0, false, s.sendResult(msg.ID, result)
		}
		return 0, false, nil
	case "textDocument/didOpen":
		var params domain.DidOpenTextDocumentParams
		if err := decodeParams(msg.Params, &params); err != nil {
			s.logf("invalid didOpen params: %v", err)
			return 0, false, nil
		}
		return s.publishNotifications(s.session.DidOpen(ctx, params))
	case "textDocument/didChange":
		var params domain.DidChangeTextDocumentParams
		if err := decodeParams(msg.Params, &params); err != nil {
			s.logf("invalid didChange params: %v", err)
			return 0, false, nil
		}
		return s.publishNotifications(s.session.DidChange(ctx, params))
	case "textDocument/didSave":
		var params domain.DidSaveTextDocumentParams
		if err := decodeParams(msg.Params, &params); err != nil {
			s.logf("invalid didSave params: %v", err)
			return 0, false, nil
		}
		return s.publishNotifications(s.session.DidSave(ctx, params))
	case "textDocument/didClose":
		var params domain.DidCloseTextDocumentParams
		if err := decodeParams(msg.Params, &params); err != nil {
			s.logf("invalid didClose params: %v", err)
			return 0, false, nil
		}
		return s.publishNotifications(s.session.DidClose(ctx, params))
	case "workspace/didChangeWatchedFiles":
		var params domain.DidChangeWatchedFilesParams
		if err := decodeParams(msg.Params, &params); err != nil {
			s.logf("invalid didChangeWatchedFiles params: %v", err)
			return 0, false, nil
		}
		return s.publishNotifications(s.session.DidChangeWatchedFiles(ctx, params))
	default:
		if hasID {
			return 0, false, s.sendError(msg.ID, codeMethodNotFound, "Method not found")
		}
		return 0, false, nil
	}
}

func decodeParams(raw json.RawMessage, v any) error {
	if len(raw) == 0 {
		return errors.New("missing params")
	}
	return json.Unmarshal(raw, v)
}

func (s *server) publishNotifications(params []domain.PublishDiagnosticsParams) (int, bool, error) {
	for _, p := range params {
		if err := s.sendNotification("textDocument/publishDiagnostics", p); err != nil {
			return 0, false, err
		}
	}
	return 0, false, nil
}

func (s *server) sendResult(id json.RawMessage, result any) error {
	return s.writeMessage(successResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func (s *server) sendError(id json.RawMessage, code int, message string) error {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return s.writeMessage(errorResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   rpcError{Code: code, Message: message},
	})
}

func (s *server) sendNotification(method string, params any) error {
	return s.writeMessage(notification{JSONRPC: "2.0", Method: method, Params: params})
}

func (s *server) sendServerRequest(id any, method string, params any) error {
	return s.writeMessage(serverRequest{JSONRPC: "2.0", ID: id, Method: method, Params: params})
}

func (s *server) writeMessage(v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(body))
	if _, err := io.WriteString(s.out, header); err != nil {
		return err
	}
	_, err = s.out.Write(body)
	return err
}
