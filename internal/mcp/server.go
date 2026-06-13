package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ToolHandler processes a tool call and returns text output or an error.
type ToolHandler func(ctx context.Context, args map[string]any) (string, error)

// Tool is a single MCP tool definition.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     ToolHandler
}

// Server is a newline-delimited JSON-RPC 2.0 MCP server over stdio.
type Server struct {
	Name    string
	Version string
	tools   map[string]*Tool
	list    []map[string]any
}

func New(name, version string) *Server {
	return &Server{
		Name:    name,
		Version: version,
		tools:   make(map[string]*Tool),
	}
}

func (s *Server) Add(t *Tool) {
	s.tools[t.Name] = t
	s.list = append(s.list, map[string]any{
		"name":        t.Name,
		"description": t.Description,
		"inputSchema": t.InputSchema,
	})
}

// Run reads newline-delimited JSON-RPC messages from stdin and writes responses to stdout.
func (s *Server) Run(ctx context.Context) error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			s.writeErr(nil, -32700, "parse error")
			continue
		}

		// Notifications require no response.
		if strings.HasPrefix(req.Method, "notifications/") {
			continue
		}

		var id any
		_ = json.Unmarshal(req.ID, &id)
		s.dispatch(ctx, req, id)
	}
	return scanner.Err()
}

func (s *Server) dispatch(ctx context.Context, req rpcRequest, id any) {
	switch req.Method {
	case "initialize":
		s.write(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": s.Name, "version": s.Version},
			},
		})

	case "ping":
		s.write(rpcResponse{JSONRPC: "2.0", ID: id, Result: map[string]any{}})

	case "tools/list":
		s.write(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result:  map[string]any{"tools": s.list},
		})

	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			s.writeErr(id, -32602, "invalid params")
			return
		}
		tool, ok := s.tools[p.Name]
		if !ok {
			s.writeErr(id, -32601, "tool not found: "+p.Name)
			return
		}
		if p.Arguments == nil {
			p.Arguments = map[string]any{}
		}
		text, err := tool.Handler(ctx, p.Arguments)
		if err != nil {
			log.Printf("[mcp] tool %s error: %v", p.Name, err)
			s.write(rpcResponse{
				JSONRPC: "2.0",
				ID:      id,
				Result: map[string]any{
					"content": []map[string]any{{"type": "text", "text": "Error: " + err.Error()}},
					"isError": true,
				},
			})
			return
		}
		s.write(rpcResponse{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
			},
		})

	default:
		s.writeErr(id, -32601, "method not found: "+req.Method)
	}
}

func (s *Server) write(r rpcResponse) {
	data, _ := json.Marshal(r)
	fmt.Fprintf(os.Stdout, "%s\n", data)
}

func (s *Server) writeErr(id any, code int, msg string) {
	s.write(rpcResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msg},
	})
}
