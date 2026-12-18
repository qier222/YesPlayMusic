package mcp

import (
	"errors"
	"sort"
	"strings"
)

// Tool is one tool the server offers.
type Tool struct {
	Name, Category, Description string
	Schema                      map[string]any
	// Core tools show in lazy mode from the start; Meta ones find and call
	// the others.
	Core, Meta bool
	// Writes is false for a tool that only reads; Destructive and
	// Idempotent are hints to the client.
	Writes, Destructive, NotIdempotent bool
	// Mutates is a tool that changes the user's data, which read-only mode
	// blocks.
	Mutates bool
	// Op is what a source must do for the tool to show; AnyOps any of them.
	Op     string
	AnyOps []string
	Run    func(args map[string]any, c *Call) (any, error)
}

// Call is what a tool is called with.
type Call struct {
	Config   Config
	Session  *Session
	Registry *Registry
	Env      Env
}

// Env is what the tools depend on of the app.
type Env interface {
	// Can tells whether a loaded source does op.
	Can(op string) bool
}

// UserError is a mistake in what the tool was asked, told to the client.
type UserError string

func (e UserError) Error() string { return string(e) }

func (t *Tool) schema() map[string]any {
	return map[string]any{
		"name": t.Name, "description": t.Description, "inputSchema": t.Schema,
		"annotations": map[string]any{
			"readOnlyHint": !t.Writes, "destructiveHint": t.Destructive,
			"idempotentHint": !t.NotIdempotent, "openWorldHint": false,
		},
	}
}

func (t *Tool) summary() map[string]any {
	m := map[string]any{"name": t.Name, "category": t.Category, "description": t.Description}
	if t.Mutates {
		m["mutatesData"] = true
	}
	if t.Destructive {
		m["destructive"] = true
	}
	return m
}

// Registry holds the tools, in the order given.
type Registry struct {
	tools  []*Tool
	byName map[string]*Tool
}

// NewRegistry holds tools.
func NewRegistry(tools []*Tool) *Registry {
	r := &Registry{byName: map[string]*Tool{}}
	for _, t := range tools {
		r.tools = append(r.tools, t)
		r.byName[t.Name] = t
	}
	return r
}

// Tool is the tool of a name, nil for none.
func (r *Registry) Tool(name string) *Tool { return r.byName[name] }

// Available tells whether a tool may be called now.
func (r *Registry) Available(t *Tool, env Env, c Config) bool {
	if c.ReadOnly && t.Mutates {
		return false
	}
	if t.Op != "" && !env.Can(t.Op) {
		return false
	}
	if len(t.AnyOps) > 0 {
		for _, op := range t.AnyOps {
			if env.Can(op) {
				return true
			}
		}
		return false
	}
	return true
}

// Counts are how many tools are available, core and found on demand.
func (r *Registry) Counts(env Env, c Config) (core, lazy int) {
	for _, t := range r.tools {
		if t.Meta || !r.Available(t, env, c) {
			continue
		}
		if t.Core {
			core++
		} else {
			lazy++
		}
	}
	return
}

// List is tools/list for a session.
func (r *Registry) List(env Env, c Config, s *Session) []map[string]any {
	out := []map[string]any{}
	for _, t := range r.tools {
		if !r.Available(t, env, c) {
			continue
		}
		if !c.Lazy {
			if !t.Meta {
				out = append(out, t.schema())
			}
			continue
		}
		if t.Core || t.Meta || s.unlocked(t) {
			out = append(out, t.schema())
		}
	}
	return out
}

// Discover finds the tools of a category or matching a query, and unlocks
// them for the session.
func (r *Registry) Discover(env Env, c Config, s *Session, category, query string, withSchema, enable bool) map[string]any {
	category = strings.ToLower(strings.TrimSpace(category))
	query = strings.ToLower(strings.TrimSpace(query))
	counts := map[string]int{}
	var matched []*Tool
	for _, t := range r.tools {
		if t.Core || t.Meta || !r.Available(t, env, c) {
			continue
		}
		counts[t.Category]++
		if category != "" && strings.ToLower(t.Category) != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(t.Name+" "+t.Category+" "+t.Description), query) {
			continue
		}
		matched = append(matched, t)
	}
	changed := false
	if enable && c.Lazy && len(matched) > 0 {
		changed = s.unlock(category, query == "", matched)
		if changed {
			s.Notify("notifications/tools/list_changed")
		}
	}
	tools := []map[string]any{}
	for _, t := range matched {
		if withSchema {
			m := t.schema()
			m["category"] = t.Category
			tools = append(tools, m)
		} else {
			tools = append(tools, t.summary())
		}
	}
	out := map[string]any{
		"lazyLoading": c.Lazy, "categories": counts, "matchedCount": len(matched), "tools": tools,
		"usage": "Call any discovered tool directly (if your client refreshed tools/list) or via ypm_call_tool(name, arguments).",
	}
	if changed {
		out["unlockedInSession"] = true
	}
	return out
}

// CallTool runs a tool, its failures told as the tool's result.
func (r *Registry) CallTool(name string, args map[string]any, call *Call) map[string]any {
	t := r.byName[name]
	if t == nil {
		return ToolResult(map[string]any{"error": "Unknown tool: " + name, "hint": "Use ypm_discover_tools to see available tools."}, true)
	}
	if !r.Available(t, call.Env, call.Config) {
		reason := `Tool "` + name + `" is not supported by any currently loaded music source.`
		if call.Config.ReadOnly && t.Mutates {
			reason = `Tool "` + name + `" is disabled because MCP read-only mode is enabled.`
		}
		return ToolResult(map[string]any{"error": reason}, true)
	}
	res, err := t.Run(args, call)
	if err != nil {
		var coded interface{ Code() string }
		if errors.As(err, &coded) {
			return ToolResult(map[string]any{"error": err.Error(), "code": coded.Code()}, true)
		}
		return ToolResult(map[string]any{"error": err.Error()}, true)
	}
	if res == nil {
		res = map[string]any{"ok": true}
	}
	return ToolResult(res, false)
}

// Categories are the categories of the tools found on demand, sorted.
func (r *Registry) Categories() []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range r.tools {
		if !t.Core && !t.Meta && !seen[t.Category] {
			seen[t.Category] = true
			out = append(out, t.Category)
		}
	}
	sort.Strings(out)
	return out
}
