package mcp

import (
	"encoding/base64"
	"encoding/json"
)

// ProtocolVersion is the version answered when the client's is unknown.
const ProtocolVersion = "2025-03-26"

// SupportedVersions are those the server speaks.
var SupportedVersions = []string{"2025-03-26", "2024-11-05"}

// JSON-RPC error codes.
const (
	CodeParse          = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternal       = -32603
)

// Error is a JSON-RPC error.
type Error struct {
	Code    int
	Message string
}

func (e *Error) Error() string { return e.Message }

// Result is a JSON-RPC answer.
func Result(id, result any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "result": result}
}

// Failure is a JSON-RPC error answer.
func Failure(id any, code int, message string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}}
}

// Notification is a JSON-RPC notification.
func Notification(method string) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": method}
}

// Image is data a tool answers with a picture.
type Image struct {
	Data  any
	Bytes []byte
	Mime  string
}

// ToolResult is a tool's answer as MCP carries it.
func ToolResult(data any, isError bool) map[string]any {
	var content []map[string]any
	img, ok := data.(Image)
	if ok {
		data = img.Data
	}
	text, isText := data.(string)
	if !isText {
		b, _ := json.Marshal(data)
		text = string(b)
	}
	content = append(content, map[string]any{"type": "text", "text": text})
	if ok {
		content = append(content, map[string]any{"type": "image", "mimeType": img.Mime, "data": base64.StdEncoding.EncodeToString(img.Bytes)})
	}
	out := map[string]any{"content": content}
	if isError {
		out["isError"] = true
	}
	return out
}
