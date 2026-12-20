package mcpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestParseModules(t *testing.T) {
	all, err := ParseModules("")
	if err != nil {
		t.Fatalf("empty modules error: %v", err)
	}
	if len(all) != len(AllModules) {
		t.Fatalf("got %d modules, want %d", len(all), len(AllModules))
	}

	sub, err := ParseModules("task, project, task, unknown_mod")
	if err != nil {
		t.Fatalf("valid subset error: %v", err)
	}
	if len(sub) != 2 || sub[0] != "task" || sub[1] != "project" {
		t.Fatalf("unexpected subset: %v", sub)
	}

	if _, err := ParseModules("invalid_only"); err == nil {
		t.Fatalf("expected error for invalid_only")
	}
}

func TestValidateToken(t *testing.T) {
	if err := ValidateToken("", false); err == nil {
		t.Fatal("expected error for empty token")
	}
	if err := ValidateToken("bad_token", false); err == nil {
		t.Fatal("expected error for non-dtp token")
	}
	if err := ValidateToken("dtp_abc123", false); err != nil {
		t.Fatalf("unexpected error for dtp token: %v", err)
	}
	if err := ValidateToken("any_token", true); err != nil {
		t.Fatalf("unexpected error when allowAny=true: %v", err)
	}
}

func TestHTTPAuthAndModulesAndToolCall(t *testing.T) {
	// Mock DooTask backend API
	var lastAuth string
	var lastPath string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastAuth = r.Header.Get("Authorization")
		lastPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/project/lists":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1,
				"msg": "success",
				"data": map[string]any{
					"data": []map[string]any{
						{"id": 101, "name": "Demo Project"},
					},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":  1,
				"msg":  "success",
				"data": map[string]any{"ok": true},
			})
		}
	}))
	defer backend.Close()

	mcpHTTP := httptest.NewServer(NewHTTPHandler(Config{
		ServerURL: backend.URL,
		Version:   "test",
	}))
	defer mcpHTTP.Close()

	// 1. 缺少 token 返回 401
	resp, err := http.Post(mcpHTTP.URL+"/mcp", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("missing token status = %d, want 401", resp.StatusCode)
	}

	// 2. 非法 modules 返回 400
	req, _ := http.NewRequest(http.MethodPost, mcpHTTP.URL+"/mcp?modules=nonexistent", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer dtp_secret123")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid modules status = %d, want 400", resp.StatusCode)
	}

	// 3. 使用官方 MCP Client 通过 Streamable HTTP 连接（全量模块 = 15 个工具）
	ctx := context.Background()
	authRT := &bearerRoundTripper{token: "dtp_secret123", base: http.DefaultTransport}
	httpClient := &http.Client{Transport: authRT}

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   mcpHTTP.URL + "/mcp",
		HTTPClient: httpClient,
	}, nil)
	if err != nil {
		t.Fatalf("connect full mcp failed: %v", err)
	}
	defer session.Close()

	listRes, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(listRes.Tools) != 15 {
		t.Fatalf("full mode tools count = %d, want 15", len(listRes.Tools))
	}

	// 验证只读工具注解正确设置
	readOnlyCount := 0
	for _, tool := range listRes.Tools {
		if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
			readOnlyCount++
		}
	}
	if readOnlyCount != 9 {
		t.Fatalf("readOnly tools count = %d, want 9", readOnlyCount)
	}

	// 4. 实际调用 query_project action=list，确认鉴权透传与结果返回
	callRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "query_project",
		Arguments: map[string]any{"action": "list"},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if callRes.IsError {
		t.Fatalf("CallTool returned tool error: %+v", callRes.Content)
	}
	if lastAuth != "Bearer dtp_secret123" {
		t.Fatalf("backend Authorization = %q, want Bearer dtp_secret123", lastAuth)
	}
	if lastPath != "/api/project/lists" {
		t.Fatalf("backend path = %q, want /api/project/lists", lastPath)
	}
	if len(callRes.Content) == 0 {
		t.Fatal("empty tool result content")
	}
	tc, ok := callRes.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(tc.Text, "Demo Project") {
		t.Fatalf("unexpected tool result text: %+v", callRes.Content[0])
	}

	// 5. 测试 ?modules=task,project 只暴露 4 个工具
	subClient := mcp.NewClient(&mcp.Implementation{Name: "test-sub", Version: "1.0"}, nil)
	subSession, err := subClient.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:   mcpHTTP.URL + "/mcp?modules=task,project",
		HTTPClient: httpClient,
	}, nil)
	if err != nil {
		t.Fatalf("connect subset mcp failed: %v", err)
	}
	defer subSession.Close()

	subTools, err := subSession.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("subset ListTools failed: %v", err)
	}
	if len(subTools.Tools) != 4 {
		t.Fatalf("subset tools count = %d, want 4", len(subTools.Tools))
	}
}

type bearerRoundTripper struct {
	token string
	base  http.RoundTripper
}

func (b *bearerRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	clone := r.Clone(r.Context())
	clone.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(clone)
}
