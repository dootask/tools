// Package mcpserver 实现 doo 内置的 MCP（Model Context Protocol）服务端。
//
// 支持三种运行形态：
//   - Streamable HTTP（/mcp）：MCP 2025+ 标准远程协议
//   - Legacy SSE（/sse）：兼容旧版 SSE 客户端
//   - Stdio（--stdio）：本地命令行直连模式
//
// 鉴权与隔离：
//   - HTTP 模式按请求提取 Authorization: Bearer dtp_xxx（或 ?token=dtp_xxx），
//     为每个会话构造独立的 dootask.Client，零共享状态，天然支持多用户并发。
//   - 支持通过 ?modules=task,project,search 按需启用指定模块，默认启用全部 8 个模块（15 个工具）。
package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// DefaultCompatVersion 随请求发送给 DooTask 后端的兼容版本号。
	DefaultCompatVersion = "1.11.0"
	// AccessTokenPrefix DooTask 个人访问令牌前缀。
	AccessTokenPrefix = "dtp_"
)

// AllModules 按展示顺序排列的全部可选模块 key。
var AllModules = []string{
	"search",
	"project",
	"task",
	"field",
	"dialog",
	"message",
	"file",
	"report",
	"app",
}

// Config 定义 MCP 服务启动参数。
type Config struct {
	ServerURL      string        // DooTask 后端地址，默认 http://nginx
	Version        string        // doo 版本号（用于 MCP Implementation.Version）
	CompatVersion  string        // 发给 DooTask 的 Version 头，默认 1.11.0
	RequestTimeout time.Duration // 调用 DooTask 接口的超时时间，默认 30s
	Port           int           // MCP HTTP 监听端口，默认 7000
	HealthPort     int           // 健康检查与指南页端口（<=0 表示不启动独立端口）
	GuideDir       string        // 指南页静态构建目录（可选）
	DefaultModules []string      // 默认启用的模块（空表示全部）
	AllowAnyToken  bool          // 是否放行非 dtp_ 前缀的 token（仅本地调试/stdio 用）
	Logger         *slog.Logger
}

func (c *Config) normalize() {
	if strings.TrimSpace(c.ServerURL) == "" {
		c.ServerURL = "http://nginx"
	}
	c.ServerURL = strings.TrimRight(c.ServerURL, "/")
	if c.Version == "" {
		c.Version = "dev"
	}
	if c.CompatVersion == "" {
		c.CompatVersion = DefaultCompatVersion
	}
	if c.RequestTimeout <= 0 {
		c.RequestTimeout = 30 * time.Second
	}
	if c.Port <= 0 {
		c.Port = 7000
	}
	if c.Logger == nil {
		c.Logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}
}

// ParseModules 解析逗号分隔的模块列表。
// 空输入返回全部模块；未知模块名会被忽略，若全部无效则返回错误。
func ParseModules(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "all") {
		return slices.Clone(AllModules), nil
	}
	seen := make(map[string]bool)
	var out []string
	var invalid []string
	for _, part := range strings.Split(raw, ",") {
		m := strings.ToLower(strings.TrimSpace(part))
		if m == "" {
			continue
		}
		if !slices.Contains(AllModules, m) {
			invalid = append(invalid, m)
			continue
		}
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no valid modules specified (invalid: %s; valid: %s)", strings.Join(invalid, ", "), strings.Join(AllModules, ", "))
	}
	return out, nil
}

// ExtractToken 从 HTTP 请求中提取访问令牌（优先 Authorization: Bearer，其次 ?token=）。
func ExtractToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth != "" {
		if len(auth) >= 7 && strings.EqualFold(auth[:7], "Bearer ") {
			return strings.TrimSpace(auth[7:])
		}
		return auth
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

// ValidateToken 校验令牌是否合法。
func ValidateToken(token string, allowAny bool) error {
	if token == "" {
		return errors.New(`missing authorization token: set "Authorization: Bearer dtp_xxx" header or "?token=dtp_xxx" query parameter`)
	}
	if !allowAny && !strings.HasPrefix(token, AccessTokenPrefix) {
		return errors.New(`invalid token: use a DooTask personal access token starting with "dtp_" (Settings -> Access tokens)`)
	}
	return nil
}

// NewMCPServer 为单个会话/客户端构造独立的 *mcp.Server，仅注册启用的模块工具。
func NewMCPServer(client *dootask.Client, version string, modules []string) *mcp.Server {
	return newMCPServerWithAppStore(client, nil, version, modules)
}

func newMCPServerWithAppStore(client *dootask.Client, appClient *appStoreClient, version string, modules []string) *mcp.Server {
	if len(modules) == 0 {
		modules = AllModules
	}
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "dootask-mcp",
		Version: version,
	}, nil)

	enabled := make(map[string]bool, len(modules))
	for _, m := range modules {
		enabled[m] = true
	}

	if enabled["search"] {
		registerSearchAndUserTools(s, client)
	}
	if enabled["project"] {
		registerProjectTools(s, client)
	}
	if enabled["task"] {
		registerTaskTools(s, client)
	}
	if enabled["field"] {
		registerFieldTools(s, client)
	}
	if enabled["dialog"] {
		registerDialogTools(s, client)
	}
	if enabled["message"] {
		registerMessageTools(s, client)
	}
	if enabled["file"] {
		registerFileTools(s, client)
	}
	if enabled["report"] {
		registerReportTools(s, client)
	}
	if enabled["app"] {
		registerAppTools(s, appClient)
	}

	return s
}

// NewHTTPHandler 构造同时支持 /mcp（Streamable HTTP）、/sse（Legacy SSE）与 /healthz 的 HTTP Handler。
func NewHTTPHandler(cfg Config) http.Handler {
	cfg.normalize()

	newClientForReq := func(r *http.Request) (*mcp.Server, error) {
		token := ExtractToken(r)
		if err := ValidateToken(token, cfg.AllowAnyToken); err != nil {
			return nil, err
		}
		modules := cfg.DefaultModules
		if q := r.URL.Query().Get("modules"); strings.TrimSpace(q) != "" {
			parsed, err := ParseModules(q)
			if err != nil {
				return nil, err
			}
			modules = parsed
		}
		client := dootask.NewClient(
			token,
			dootask.WithServer(cfg.ServerURL),
			dootask.WithTimeout(cfg.RequestTimeout),
			dootask.WithVersion(cfg.CompatVersion),
		)
		appClient := newAppStoreClient(cfg.ServerURL, token, cfg.CompatVersion, cfg.RequestTimeout)
		return newMCPServerWithAppStore(client, appClient, cfg.Version, modules), nil
	}

	streamable := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		srv, err := newClientForReq(r)
		if err != nil {
			cfg.Logger.Warn("rejected streamable mcp request", "err", err)
			return nil
		}
		return srv
	}, &mcp.StreamableHTTPOptions{
		Logger:                     cfg.Logger,
		SessionTimeout:             30 * time.Minute,
		DisableLocalhostProtection: true,
	})

	sseHandler := mcp.NewSSEHandler(func(r *http.Request) *mcp.Server {
		srv, err := newClientForReq(r)
		if err != nil {
			cfg.Logger.Warn("rejected sse mcp request", "err", err)
			return nil
		}
		return srv
	}, nil)

	authWrap := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			setCORS(w)
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			// SSE 的 POST 消息回传端点携带 sessionid，无需重复校验 token
			if r.URL.Query().Get("sessionid") == "" {
				if err := ValidateToken(ExtractToken(r), cfg.AllowAnyToken); err != nil {
					writeJSONError(w, http.StatusUnauthorized, err.Error())
					return
				}
				if q := r.URL.Query().Get("modules"); strings.TrimSpace(q) != "" {
					if _, err := ParseModules(q); err != nil {
						writeJSONError(w, http.StatusBadRequest, err.Error())
						return
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}

	mux := http.NewServeMux()
	mux.Handle("/mcp", authWrap(streamable))
	mux.Handle("/mcp/", authWrap(streamable))
	mux.Handle("/sse", authWrap(sseHandler))
	mux.Handle("/sse/", authWrap(sseHandler))
	mux.HandleFunc("/healthz", handleHealth)
	mux.HandleFunc("/health", handleHealth)
	return mux
}

// NewGuideHandler 构造健康检查与指南页静态资源 HTTP Handler（7001 端口）。
func NewGuideHandler(guideDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealth)
	mux.HandleFunc("/health", handleHealth)

	if strings.TrimSpace(guideDir) != "" {
		absDir, _ := filepath.Abs(guideDir)
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			clean := filepath.Clean("/" + r.URL.Path)
			rel := strings.TrimPrefix(clean, "/")
			if rel == "" {
				rel = "index.html"
			}
			target := filepath.Join(absDir, rel)
			if !strings.HasPrefix(target, absDir) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if info, err := os.Stat(target); err == nil && !info.IsDir() {
				http.ServeFile(w, r, target)
				return
			}
			fallback := filepath.Join(absDir, "index.html")
			if _, err := os.Stat(fallback); err == nil {
				http.ServeFile(w, r, fallback)
				return
			}
			http.NotFound(w, r)
		})
	}
	return mux
}

// RunHTTP 启动 MCP HTTP 服务（及可选的指南页/健康检查服务），阻塞直到 ctx 取消。
func RunHTTP(ctx context.Context, cfg Config) error {
	cfg.normalize()

	mcpSrv := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", cfg.Port),
		Handler:           NewHTTPHandler(cfg),
		ReadHeaderTimeout: 15 * time.Second,
	}

	errCh := make(chan error, 2)
	go func() {
		cfg.Logger.Info("DooTask MCP server listening", "addr", mcpSrv.Addr, "server", cfg.ServerURL)
		if err := mcpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("mcp server: %w", err)
		}
	}()

	var guideSrv *http.Server
	if cfg.HealthPort > 0 {
		guideSrv = &http.Server{
			Addr:              fmt.Sprintf("0.0.0.0:%d", cfg.HealthPort),
			Handler:           NewGuideHandler(cfg.GuideDir),
			ReadHeaderTimeout: 15 * time.Second,
		}
		go func() {
			cfg.Logger.Info("DooTask MCP guide/health server listening", "addr", guideSrv.Addr, "guideDir", cfg.GuideDir)
			if err := guideSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("guide server: %w", err)
			}
		}()
	}

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mcpSrv.Shutdown(shutCtx)
		if guideSrv != nil {
			_ = guideSrv.Shutdown(shutCtx)
		}
		return nil
	case err := <-errCh:
		return err
	}
}

// RunStdio 以标准输入输出（stdio）模式运行 MCP Server，适合本地 AI 客户端直连。
func RunStdio(ctx context.Context, cfg Config, token string) error {
	cfg.normalize()
	if err := ValidateToken(token, cfg.AllowAnyToken); err != nil {
		return err
	}
	client := dootask.NewClient(
		token,
		dootask.WithServer(cfg.ServerURL),
		dootask.WithTimeout(cfg.RequestTimeout),
		dootask.WithVersion(cfg.CompatVersion),
	)
	appClient := newAppStoreClient(cfg.ServerURL, token, cfg.CompatVersion, cfg.RequestTimeout)
	srv := newMCPServerWithAppStore(client, appClient, cfg.Version, cfg.DefaultModules)
	return srv.Run(ctx, &mcp.StdioTransport{})
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Mcp-Session-Id, Last-Event-ID")
	w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
}

func writeJSONError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": msg,
	})
}

// --- 工具返回与注解辅助函数 ---

func boolPtr(v bool) *bool { return &v }

func readOnlyAnnotations(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:          title,
		ReadOnlyHint:   true,
		IdempotentHint: true,
		OpenWorldHint:  boolPtr(false),
	}
}

func writeAnnotations(title string, destructive bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		DestructiveHint: boolPtr(destructive),
		OpenWorldHint:   boolPtr(false),
	}
}

// jsonResult 将任意结构体/map 序列化为可读 JSON 文本返回给 MCP 客户端。
func jsonResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal result: %w", err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(b)},
		},
	}, nil, nil
}
