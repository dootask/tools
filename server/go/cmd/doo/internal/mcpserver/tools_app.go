package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	appStoreMaxBodyBytes = 2 * 1024 * 1024 // 读取 AppStore 响应体上限 2MB
	mcpMaxOutputChars    = 60000           // 单次返回给 LLM 的最大字符数，防止打爆上下文
)

// appStoreClient 供 MCP app 模块调用 AppStore /internal/cli/* 接口的轻量客户端。
// 与主程序 /api/* 不同，AppStore 响应格式为 {code, message, data}（code == 200 成功）。
type appStoreClient struct {
	serverURL  string
	token      string
	version    string
	httpClient *http.Client
}

func newAppStoreClient(serverURL, token, version string, timeout time.Duration) *appStoreClient {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &appStoreClient{
		serverURL:  strings.TrimRight(strings.TrimSpace(serverURL), "/"),
		token:      strings.TrimSpace(token),
		version:    strings.TrimSpace(version),
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (c *appStoreClient) do(ctx context.Context, method, path string, query map[string]string, body any, out any) error {
	if c == nil || c.serverURL == "" {
		return fmt.Errorf("appstore client is not configured")
	}
	u := c.serverURL + "/appstore/api/v1" + path
	if len(query) > 0 {
		vals := url.Values{}
		for k, v := range query {
			if v != "" {
				vals.Set(k, v)
			}
		}
		if enc := vals.Encode(); enc != "" {
			u += "?" + enc
		}
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil {
		return err
	}
	if strings.HasPrefix(c.token, AccessTokenPrefix) || strings.HasPrefix(c.token, "dta_") {
		req.Header.Set("Authorization", "Bearer "+c.token)
	} else if c.token != "" {
		req.Header.Set("Token", c.token)
	}
	req.Header.Set("User-Agent", "dootask-mcp")
	if c.version != "" {
		req.Header.Set("Version", c.version)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request appstore failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, appStoreMaxBodyBytes+1))
	if err != nil {
		return fmt.Errorf("read appstore response: %w", err)
	}
	if len(data) > appStoreMaxBodyBytes {
		return fmt.Errorf("appstore response exceeded %d bytes limit", appStoreMaxBodyBytes)
	}

	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return fmt.Errorf("appstore HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if envelope.Code != 200 {
		msg := strings.TrimSpace(envelope.Message)
		if msg == "" {
			msg = fmt.Sprintf("appstore error code %d", envelope.Code)
		}
		return fmt.Errorf("%s", msg)
	}
	if out != nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			return fmt.Errorf("decode appstore data: %w", err)
		}
	}
	return nil
}

// ---- AppStore CLI 数据结构 ----

type appCliSummary struct {
	AppID        string `json:"app_id"`
	Name         string `json:"name,omitempty"`
	Description  string `json:"description,omitempty"`
	Version      string `json:"version,omitempty"`
	Title        string `json:"title,omitempty"`
	CommandCount int    `json:"command_count"`
}

type appCliCatalog struct {
	AppID    string          `json:"app_id"`
	Version  string          `json:"version"`
	Source   string          `json:"source"`
	Title    string          `json:"title,omitempty"`
	Commands []appCliCommand `json:"commands"`
}

type appCliCommand struct {
	Name        string        `json:"name"`
	Summary     string        `json:"summary,omitempty"`
	Description string        `json:"description,omitempty"`
	Method      string        `json:"method"`
	Path        string        `json:"path"`
	HasBody     bool          `json:"has_body"`
	Params      []appCliParam `json:"params"`
	Tags        []string      `json:"tags,omitempty"`
}

type appCliParam struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Default     any    `json:"default,omitempty"`
	Enum        []any  `json:"enum,omitempty"`
	Description string `json:"description,omitempty"`
}

type appCliCallResult struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type,omitempty"`
	JSON        any    `json:"json,omitempty"`
	Text        string `json:"text,omitempty"`
}

func (cat *appCliCatalog) findCommand(name string) *appCliCommand {
	for i := range cat.Commands {
		if strings.EqualFold(cat.Commands[i].Name, name) {
			return &cat.Commands[i]
		}
	}
	return nil
}

func isReadOnlyHTTPMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead:
		return true
	default:
		return false
	}
}

func stringifyArgs(in map[string]any) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if v == nil {
			continue
		}
		switch val := v.(type) {
		case string:
			out[k] = val
		case bool:
			out[k] = strconv.FormatBool(val)
		case float64:
			if val == float64(int64(val)) {
				out[k] = strconv.FormatInt(int64(val), 10)
			} else {
				out[k] = strconv.FormatFloat(val, 'f', -1, 64)
			}
		default:
			if b, err := json.Marshal(val); err == nil {
				out[k] = string(b)
			} else {
				out[k] = fmt.Sprintf("%v", val)
			}
		}
	}
	return out
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

func truncatedJSONResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal result: %w", err)
	}
	text := string(b)
	if len(text) > mcpMaxOutputChars {
		text = truncateUTF8(text, mcpMaxOutputChars) + "\n... [output truncated; narrow your query parameters or page size]"
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: text},
		},
	}, nil, nil
}

// ---- MCP 工具输入定义 ----

type queryAppInput struct {
	Action  string         `json:"action" jsonschema:"Operation: list_apps (list installed callable apps), list_commands (list commands of an app), get_command (get full parameter schema of one command), call (execute a read-only GET/HEAD command)"`
	AppID   string         `json:"app_id,omitempty" jsonschema:"Target app ID (required for list_commands, get_command, call), e.g. approve, okr, meeting-room"`
	Command string         `json:"command,omitempty" jsonschema:"Command name (required for get_command and call)"`
	Keyword string         `json:"keyword,omitempty" jsonschema:"Optional keyword filter for list_commands (matches name, summary, description, tags)"`
	Tag     string         `json:"tag,omitempty" jsonschema:"Optional tag filter for list_commands"`
	Method  string         `json:"method,omitempty" jsonschema:"Optional HTTP method filter for list_commands, e.g. GET, POST"`
	Refresh bool           `json:"refresh,omitempty" jsonschema:"Set true to bypass spec cache on list_commands or get_command"`
	Args    map[string]any `json:"args,omitempty" jsonschema:"Path or query parameters for action=call (key-value map)"`
}

type manageAppInput struct {
	AppID   string         `json:"app_id" jsonschema:"Target app ID (from query_app action=list_apps)"`
	Command string         `json:"command" jsonschema:"Command name to execute (from query_app action=list_commands / get_command)"`
	Args    map[string]any `json:"args,omitempty" jsonschema:"Path, query, or simple top-level body parameters (key-value map)"`
	Data    any            `json:"data,omitempty" jsonschema:"Full JSON request body for complex or nested payloads (overrides body fields in args)"`
}

func registerAppTools(s *mcp.Server, appClient *appStoreClient) {
	if appClient == nil {
		return
	}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_app",
		Description: "Discover and read from installed DooTask apps (e.g. approve, okr, meeting-room, asset-hub, kpi). Typical flow: 1) action=list_apps to see installed apps; 2) action=list_commands to browse an app's commands (supports keyword/tag/method filter); 3) action=get_command to inspect exact parameters before calling; 4) action=call to run read-only (GET/HEAD) commands. For mutating commands (POST/PUT/PATCH/DELETE), use manage_app.",
		Annotations: readOnlyAnnotations("Query Installed Apps"),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in queryAppInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list_apps":
			var apps []appCliSummary
			if err := appClient.do(ctx, http.MethodGet, "/internal/cli/apps", nil, nil, &apps); err != nil {
				return nil, nil, err
			}
			if apps == nil {
				apps = []appCliSummary{}
			}
			return truncatedJSONResult(map[string]any{
				"total": len(apps),
				"apps":  apps,
			})

		case "list_commands":
			appID := strings.TrimSpace(in.AppID)
			if appID == "" {
				return nil, nil, fmt.Errorf("app_id is required for action=list_commands")
			}
			var q map[string]string
			if in.Refresh {
				q = map[string]string{"refresh": "1"}
			}
			var cat appCliCatalog
			if err := appClient.do(ctx, http.MethodGet, "/internal/cli/"+url.PathEscape(appID)+"/spec", q, nil, &cat); err != nil {
				return nil, nil, err
			}
			kw := strings.ToLower(strings.TrimSpace(in.Keyword))
			tagFilter := strings.ToLower(strings.TrimSpace(in.Tag))
			methodFilter := strings.ToUpper(strings.TrimSpace(in.Method))

			type compactCommand struct {
				Name     string   `json:"name"`
				Method   string   `json:"method"`
				ReadOnly bool     `json:"read_only"`
				Summary  string   `json:"summary,omitempty"`
				Tags     []string `json:"tags,omitempty"`
			}
			matched := make([]compactCommand, 0, len(cat.Commands))
			for _, cmd := range cat.Commands {
				if methodFilter != "" && !strings.EqualFold(cmd.Method, methodFilter) {
					continue
				}
				if tagFilter != "" {
					hasTag := false
					for _, t := range cmd.Tags {
						if strings.EqualFold(t, tagFilter) {
							hasTag = true
							break
						}
					}
					if !hasTag {
						continue
					}
				}
				if kw != "" {
					hay := strings.ToLower(cmd.Name + " " + cmd.Summary + " " + cmd.Description + " " + strings.Join(cmd.Tags, " "))
					if !strings.Contains(hay, kw) {
						continue
					}
				}
				matched = append(matched, compactCommand{
					Name:     cmd.Name,
					Method:   cmd.Method,
					ReadOnly: isReadOnlyHTTPMethod(cmd.Method),
					Summary:  cmd.Summary,
					Tags:     cmd.Tags,
				})
			}
			return truncatedJSONResult(map[string]any{
				"app_id":   cat.AppID,
				"title":    cat.Title,
				"version":  cat.Version,
				"total":    len(cat.Commands),
				"matched":  len(matched),
				"commands": matched,
			})

		case "get_command":
			appID := strings.TrimSpace(in.AppID)
			cmdName := strings.TrimSpace(in.Command)
			if appID == "" || cmdName == "" {
				return nil, nil, fmt.Errorf("app_id and command are required for action=get_command")
			}
			var q map[string]string
			if in.Refresh {
				q = map[string]string{"refresh": "1"}
			}
			var cat appCliCatalog
			if err := appClient.do(ctx, http.MethodGet, "/internal/cli/"+url.PathEscape(appID)+"/spec", q, nil, &cat); err != nil {
				return nil, nil, err
			}
			cmd := cat.findCommand(cmdName)
			if cmd == nil {
				return nil, nil, fmt.Errorf("command %q not found in app %q (use query_app action=list_commands to see available commands)", cmdName, appID)
			}
			return truncatedJSONResult(map[string]any{
				"app_id":      cat.AppID,
				"command":     cmd.Name,
				"method":      cmd.Method,
				"read_only":   isReadOnlyHTTPMethod(cmd.Method),
				"path":        cmd.Path,
				"summary":     cmd.Summary,
				"description": cmd.Description,
				"tags":        cmd.Tags,
				"has_body":    cmd.HasBody,
				"params":      cmd.Params,
			})

		case "call":
			appID := strings.TrimSpace(in.AppID)
			cmdName := strings.TrimSpace(in.Command)
			if appID == "" || cmdName == "" {
				return nil, nil, fmt.Errorf("app_id and command are required for action=call")
			}
			var cat appCliCatalog
			if err := appClient.do(ctx, http.MethodGet, "/internal/cli/"+url.PathEscape(appID)+"/spec", nil, nil, &cat); err != nil {
				return nil, nil, err
			}
			cmd := cat.findCommand(cmdName)
			if cmd == nil {
				return nil, nil, fmt.Errorf("command %q not found in app %q", cmdName, appID)
			}
			if !isReadOnlyHTTPMethod(cmd.Method) {
				return nil, nil, fmt.Errorf("command %q uses %s (mutating); use manage_app instead of query_app", cmd.Name, cmd.Method)
			}
			payload := map[string]any{
				"command": cmd.Name,
			}
			if strArgs := stringifyArgs(in.Args); len(strArgs) > 0 {
				payload["args"] = strArgs
			}
			var res appCliCallResult
			if err := appClient.do(ctx, http.MethodPost, "/internal/cli/"+url.PathEscape(appID)+"/call", nil, payload, &res); err != nil {
				return nil, nil, err
			}
			return truncatedJSONResult(res)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list_apps, list_commands, get_command, call)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_app",
		Description: "Execute a write/mutating command (POST/PUT/PATCH/DELETE) on an installed DooTask app. Always inspect parameters via query_app (action=get_command) first. Only declared OpenAPI commands are allowed; raw path calls are disabled.",
		Annotations: writeAnnotations("Call Installed App Command", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in manageAppInput) (*mcp.CallToolResult, any, error) {
		appID := strings.TrimSpace(in.AppID)
		cmdName := strings.TrimSpace(in.Command)
		if appID == "" || cmdName == "" {
			return nil, nil, fmt.Errorf("app_id and command are required")
		}
		var cat appCliCatalog
		if err := appClient.do(ctx, http.MethodGet, "/internal/cli/"+url.PathEscape(appID)+"/spec", nil, nil, &cat); err != nil {
			return nil, nil, err
		}
		cmd := cat.findCommand(cmdName)
		if cmd == nil {
			return nil, nil, fmt.Errorf("command %q not found in app %q (use query_app action=list_commands to see available commands)", cmdName, appID)
		}
		payload := map[string]any{
			"command": cmd.Name,
		}
		if strArgs := stringifyArgs(in.Args); len(strArgs) > 0 {
			payload["args"] = strArgs
		}
		if in.Data != nil {
			payload["data"] = in.Data
		}
		var res appCliCallResult
		if err := appClient.do(ctx, http.MethodPost, "/internal/cli/"+url.PathEscape(appID)+"/call", nil, payload, &res); err != nil {
			return nil, nil, err
		}
		return truncatedJSONResult(res)
	})
}
