package commands

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
	"github.com/dootask/tools/server/go/cmd/doo/internal/mcpserver"
	"github.com/spf13/cobra"
)

func newMcpCmd() *cobra.Command {
	var (
		port          int
		healthPort    int
		guideDir      string
		modulesRaw    string
		timeoutSec    int
		stdio         bool
		allowAnyToken bool
	)

	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "启动 DooTask MCP 服务端（HTTP/SSE 或 stdio）",
		Long: `启动内置的 Model Context Protocol (MCP) 服务端，提供 17 个读写分离聚合工具，支持通过 ?modules= 按模块筛选。

远程服务模式（默认，供 DooTask MCP 插件与远程客户端连接）：
  doo mcp --server http://nginx --port 7000 --health-port 7001 --guide-dir ./guide/dist

本地 stdio 模式（供本地 AI 客户端直接拉起进程）：
  doo mcp --stdio --server https://your-dootask.com --token dtp_xxx`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var defaultModules []string
			if modulesRaw != "" {
				parsed, err := mcpserver.ParseModules(modulesRaw)
				if err != nil {
					return err
				}
				defaultModules = parsed
			}

			serverURL := cli.Opts.Server
			if serverURL == "" {
				serverURL = "http://nginx"
			}

			cfg := mcpserver.Config{
				ServerURL:      serverURL,
				Version:        Version,
				CompatVersion:  mcpserver.DefaultCompatVersion,
				RequestTimeout: time.Duration(timeoutSec) * time.Second,
				Port:           port,
				HealthPort:     healthPort,
				GuideDir:       guideDir,
				DefaultModules: defaultModules,
				AllowAnyToken:  allowAnyToken || stdio,
			}

			ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			if stdio {
				if cli.Opts.Token == "" {
					return fmt.Errorf("--stdio 模式需要提供 --token 或环境变量 DOO_TOKEN")
				}
				return mcpserver.RunStdio(ctx, cfg, cli.Opts.Token)
			}

			return mcpserver.RunHTTP(ctx, cfg)
		},
	}

	f := cmd.Flags()
	f.IntVar(&port, "port", 7000, "MCP HTTP/SSE 监听端口")
	f.IntVar(&healthPort, "health-port", 0, "健康检查与指南页监听端口（0 表示不启动独立端口）")
	f.StringVar(&guideDir, "guide-dir", "", "指南页静态资源目录（需配合 --health-port 使用）")
	f.StringVar(&modulesRaw, "modules", "", "默认启用的模块，逗号分隔（search,project,task,field,dialog,message,file,report,app；空表示全部）")
	f.IntVar(&timeoutSec, "timeout", 30, "调用 DooTask API 的超时秒数")
	f.BoolVar(&stdio, "stdio", false, "以 stdio 模式运行（本地客户端直连）")
	f.BoolVar(&allowAnyToken, "allow-any-token", false, "允许非 dtp_ 前缀的 token（仅调试使用）")

	return cmd
}
