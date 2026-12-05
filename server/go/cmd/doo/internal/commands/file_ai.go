package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
	"github.com/spf13/cobra"
)

var (
	fileAttachmentTypes = []string{"task_file", "message_file"}
	fileConflictPolices = []string{"reject", "copy"}
)

func newFileOutlineCmd() *cobra.Command {
	var depth int
	cmd := &cobra.Command{
		Use:   "outline <文件ID>",
		Short: "查看文件大纲、结构、支持能力与当前版本号",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "文件ID")
			if err != nil {
				return err
			}
			if id <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "文件ID 必须为正整数")
			}
			params := map[string]any{"id": id}
			if cmd.Flags().Changed("depth") {
				if depth < 1 || depth > 6 {
					return cli.Errorf(cli.CodeInvalidArgs, "--depth 取值范围为 1-6")
				}
				params["depth"] = depth
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out any
			if err := c.NewGetRequest("/api/file/ai/outline", params, &out); err != nil {
				return err
			}
			return cli.Output(out, nil)
		},
	}
	cmd.Flags().IntVar(&depth, "depth", 3, "大纲或树形展开深度（1-6）")
	return cmd
}

func newFileReadCmd() *cobra.Command {
	var (
		view            string
		lines           string
		startLine       int
		endLine         int
		section         string
		node            string
		depth           int
		page            string
		sheet           string
		cellRange       string
		includeFormulas bool
		slideFrom       int
		slideTo         int
		offset          int
		limit           int
		historyID       int
	)
	cmd := &cobra.Command{
		Use:   "read <文件ID>",
		Short: "按视图或分片读取文件内容（支持文本/导图/流程图/Office）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "文件ID")
			if err != nil {
				return err
			}
			if id <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "文件ID 必须为正整数")
			}

			f := cmd.Flags()
			if lines != "" && (f.Changed("start-line") || f.Changed("end-line")) {
				return cli.Errorf(cli.CodeInvalidArgs, "--lines 不能与 --start-line / --end-line 同时使用")
			}
			if lines != "" {
				s, e, err := cli.ParseLineRange(lines)
				if err != nil {
					return err
				}
				startLine, endLine = s, e
			}
			if f.Changed("start-line") && startLine <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--start-line 必须为正整数")
			}
			if f.Changed("end-line") && endLine <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--end-line 必须为正整数")
			}
			if startLine > 0 && endLine > 0 && endLine < startLine {
				return cli.Errorf(cli.CodeInvalidArgs, "结束行(%d)不能小于起始行(%d)", endLine, startLine)
			}

			params := map[string]any{"id": id}
			if view != "" {
				params["view"] = view
			}
			if startLine > 0 {
				params["start_line"] = startLine
			}
			if endLine > 0 {
				params["end_line"] = endLine
			}
			if section != "" {
				params["section_id"] = section
			}
			if node != "" {
				params["node_id"] = node
			}
			if f.Changed("depth") {
				if depth <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--depth 必须为正整数")
				}
				params["depth"] = depth
			}
			if page != "" {
				params["page_id"] = page
			}
			if f.Changed("sheet") {
				params["sheet"] = sheet
			}
			if cellRange != "" {
				params["range"] = cellRange
			}
			if includeFormulas {
				params["include_formulas"] = true
			}
			if f.Changed("slide-from") {
				if slideFrom <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--slide-from 必须为正整数")
				}
				params["slide_from"] = slideFrom
			}
			if f.Changed("slide-to") {
				if slideTo <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--slide-to 必须为正整数")
				}
				params["slide_to"] = slideTo
			}
			if f.Changed("offset") {
				if offset < 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--offset 不能为负数")
				}
				params["offset"] = offset
			}
			if f.Changed("limit") {
				if limit <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--limit 必须为正整数")
				}
				params["limit"] = limit
			}
			if f.Changed("history") {
				if historyID <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--history 必须为正整数")
				}
				params["history_id"] = historyID
			}

			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out any
			if err := c.NewGetRequest("/api/file/ai/read", params, &out); err != nil {
				return err
			}
			return cli.Output(out, nil)
		},
	}

	f := cmd.Flags()
	f.StringVar(&view, "view", "", "视图：default/markdown/html/raw/mind_outline/json/summary/xml/table")
	f.StringVar(&lines, "lines", "", "行范围（1-based，如 1:120、10:、:50）")
	f.IntVar(&startLine, "start-line", 0, "起始行（1-based）")
	f.IntVar(&endLine, "end-line", 0, "结束行（1-based）")
	f.StringVar(&section, "section", "", "章节 ID（来自 outline）")
	f.StringVar(&node, "node", "", "思维导图节点 ID")
	f.IntVar(&depth, "depth", 0, "思维导图展开深度")
	f.StringVar(&page, "page", "", "流程图页面 ID")
	f.StringVar(&sheet, "sheet", "", "Excel 工作表名或索引（0-based）")
	f.StringVar(&cellRange, "range", "", "Excel 单元格范围（如 A1:H50）")
	f.BoolVar(&includeFormulas, "include-formulas", false, "Excel 附带公式源码")
	f.IntVar(&slideFrom, "slide-from", 0, "PPT 起始页（1-based）")
	f.IntVar(&slideTo, "slide-to", 0, "PPT 结束页（1-based）")
	f.IntVar(&offset, "offset", 0, "字符分页起始偏移")
	f.IntVar(&limit, "limit", 0, "字符分页长度上限（最大 50000）")
	f.IntVar(&historyID, "history", 0, "读取指定历史版本 ID")
	return cmd
}

func newFileAttachmentCmd() *cobra.Command {
	var offset, limit int
	cmd := &cobra.Command{
		Use:   "attachment <task_file|message_file> <实体ID>",
		Short: "授权读取任务附件或消息文件的文本内容",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityType := strings.TrimSpace(args[0])
			if !containsStr(fileAttachmentTypes, entityType) {
				return cli.Errorf(cli.CodeInvalidArgs, "附件类型只能是：%s", strings.Join(fileAttachmentTypes, " / "))
			}
			entityID, err := cli.ParseInt(args[1], "实体ID")
			if err != nil {
				return err
			}
			if entityID <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "实体ID 必须为正整数")
			}

			params := map[string]any{
				"entity_type": entityType,
				"entity_id":   entityID,
			}
			if cmd.Flags().Changed("offset") {
				if offset < 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--offset 不能为负数")
				}
				params["offset"] = offset
			}
			if cmd.Flags().Changed("limit") {
				if limit <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--limit 必须为正整数")
				}
				params["limit"] = limit
			}

			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out any
			if err := c.NewGetRequest("/api/file/ai/attachment", params, &out); err != nil {
				return err
			}
			return cli.Output(out, nil)
		},
	}
	cmd.Flags().IntVar(&offset, "offset", 0, "字符分页起始偏移")
	cmd.Flags().IntVar(&limit, "limit", 0, "字符分页长度上限（最大 50000）")
	return cmd
}

func newFilePatchCmd() *cobra.Command {
	var (
		baseVersion    int
		opsRaw         string
		summary        string
		conflictPolicy string
	)
	cmd := &cobra.Command{
		Use:   "patch <文件ID>",
		Short: "结构化局部修改文件（带乐观锁与服务端 --dry-run diff 预演）",
		Long: `结构化局部修改文件（带乐观锁与服务端 --dry-run diff 预演）。

--ops 为 JSON 数组，按文件类型选用对应 op：
  文本/文档/代码 (document/code/txt):
    {"op":"replace","old_text":"原文本","new_text":"新文本"}
    {"op":"replace_lines","start_line":1,"end_line":3,"new_text":"新行内容"}
    {"op":"insert_after_heading","heading":"标题文字","content":"插入内容"}
    {"op":"append","content":"追加内容"}
  思维导图 (mind):
    {"op":"mind_add_child","parent_id":"节点ID","text":"标题","note":"备注","priority":1}
    {"op":"mind_update_node","node_id":"节点ID","text":"新标题","note":"备注","priority":1}
    {"op":"mind_delete_node","node_id":"节点ID"}
    {"op":"mind_move_node","node_id":"节点ID","new_parent_id":"目标父节点ID"}
  流程图 (drawio):
    {"op":"drawio_add_node","id":"n1","label":"标签","x":100,"y":100}
    {"op":"drawio_add_edge","source":"源节点ID","target":"目标节点ID","label":"连线文字"}
    {"op":"drawio_update_cell","cell_id":"元素ID","label":"新标签"}
    {"op":"drawio_delete_cell","cell_id":"元素ID"}
  表格 (excel):
    {"op":"excel_set_cells","sheet":0,"cells":{"A1":"值","B4":"=SUM(B2:B3)"}}
    {"op":"excel_append_rows","sheet":0,"rows":[["项目C",300]]}
    {"op":"excel_add_sheet","name":"新工作表","rows":[["列1","列2"]]}
    {"op":"excel_clear_range","sheet":0,"range":"A2:C10"}
  文档 (word, 保真原排版/页眉/表格):
    {"op":"word_replace","old_text":"原文本","new_text":"新文本","replace_all":false,"occurrence":1,"scope":"body"}
    {"op":"word_append_paragraph","text":"追加段落内容","style":"normal"}
  演示稿 (ppt, 保真原母版/样式):
    {"op":"ppt_replace","old_text":"原文本","new_text":"新文本","slide":1,"replace_all":false,"occurrence":1}`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "文件ID")
			if err != nil {
				return err
			}
			if id <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "文件ID 必须为正整数")
			}
			if !cmd.Flags().Changed("base") {
				return cli.Errorf(cli.CodeInvalidArgs, "缺少必填参数 --base（基准版本号，空白文件传 0）")
			}
			if baseVersion < 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--base 不能为负数")
			}
			if strings.TrimSpace(opsRaw) == "" {
				return cli.Errorf(cli.CodeInvalidArgs, "缺少必填参数 --ops（JSON 数组，或 @文件路径 / @-）")
			}
			if conflictPolicy != "" && !containsStr(fileConflictPolices, conflictPolicy) {
				return cli.Errorf(cli.CodeInvalidArgs, "--conflict-policy 只能是：reject / copy")
			}

			opsText, err := cli.ReadStringOrFile(opsRaw, "--ops")
			if err != nil {
				return err
			}
			var ops []any
			if err := json.Unmarshal([]byte(opsText), &ops); err != nil {
				return cli.Errorf(cli.CodeInvalidArgs, "--ops 必须是合法 JSON 数组：%v", err)
			}
			if len(ops) == 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--ops 不能为空数组")
			}

			c, err := cli.Opts.ClientWithServerDryRun()
			if err != nil {
				return err
			}
			body := map[string]any{
				"id":              id,
				"base_version_id": baseVersion,
				"operations":      ops,
				"dry_run":         cli.Opts.DryRun,
			}
			if summary != "" {
				body["summary"] = summary
			}
			if conflictPolicy != "" {
				body["conflict_policy"] = conflictPolicy
			}

			var out any
			if err := c.NewPostRequest("/api/file/ai/patch", body, &out); err != nil {
				return err
			}
			if cli.Opts.DryRun {
				cli.OK("✓ 已预演文件 #%d 的局部修改（未落盘）", id)
			} else {
				cli.OK("✓ 已局部修改文件 #%d", id)
			}
			return cli.Output(out, nil)
		},
	}
	f := cmd.Flags()
	f.IntVar(&baseVersion, "base", 0, "基准版本号（outline/read 返回的 version_id，空白文件为 0）")
	f.StringVar(&opsRaw, "ops", "", "原子操作 JSON 数组，支持 @文件路径 或 @-（从标准输入读取）")
	f.StringVar(&summary, "summary", "", "修改摘要（最多 120 字）")
	f.StringVar(&conflictPolicy, "conflict-policy", "", "Office 在线编辑冲突策略：reject（默认）或 copy（另存副本）")
	return cmd
}

func newFileWriteCmd() *cobra.Command {
	var (
		baseVersion    int
		format         string
		content        string
		file           string
		summary        string
		conflictPolicy string
	)
	cmd := &cobra.Command{
		Use:   "write <文件ID>",
		Short: "整篇覆盖写入文件（非空文件覆盖为危险操作；支持服务端 --dry-run 预演）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "文件ID")
			if err != nil {
				return err
			}
			if id <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "文件ID 必须为正整数")
			}
			if !cmd.Flags().Changed("base") {
				return cli.Errorf(cli.CodeInvalidArgs, "缺少必填参数 --base（基准版本号，空白文件传 0）")
			}
			if baseVersion < 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--base 不能为负数")
			}
			if strings.TrimSpace(format) == "" {
				return cli.Errorf(cli.CodeInvalidArgs, "--format 不能为空")
			}
			if conflictPolicy != "" && !containsStr(fileConflictPolices, conflictPolicy) {
				return cli.Errorf(cli.CodeInvalidArgs, "--conflict-policy 只能是：reject / copy")
			}

			text, _, err := cli.ReadContentInput(content, cmd.Flags().Changed("content"), file, true)
			if err != nil {
				return err
			}

			// 非 --dry-run 且覆盖已有内容（base > 0）时走危险操作确认；--dry-run 只预演不落盘，跳过确认。
			if !cli.Opts.DryRun && baseVersion > 0 {
				if err := cli.Confirm(
					fmt.Sprintf("整篇覆盖写入文件 #%d（基准版本 #%d）", id, baseVersion),
					cli.Target{Type: "file", ID: id},
				); err != nil {
					return err
				}
			}

			c, err := cli.Opts.ClientWithServerDryRun()
			if err != nil {
				return err
			}
			body := map[string]any{
				"id":              id,
				"base_version_id": baseVersion,
				"input_format":    format,
				"content":         text,
				"dry_run":         cli.Opts.DryRun,
			}
			if summary != "" {
				body["summary"] = summary
			}
			if conflictPolicy != "" {
				body["conflict_policy"] = conflictPolicy
			}

			var out any
			if err := c.NewPostRequest("/api/file/ai/write", body, &out); err != nil {
				return err
			}
			if cli.Opts.DryRun {
				cli.OK("✓ 已预演文件 #%d 的整篇写入（未落盘）", id)
			} else {
				cli.OK("✓ 已写入文件 #%d", id)
			}
			return cli.Output(out, nil)
		},
	}
	f := cmd.Flags()
	f.IntVar(&baseVersion, "base", 0, "基准版本号（outline/read 返回的 version_id，空白文件为 0）")
	f.StringVar(&format, "format", "raw", "输入格式：raw/markdown/html/mind_outline/mind_json/drawio_xml/mermaid/json/csv")
	f.StringVar(&content, "content", "", "写入内容（支持 @文件路径 或 @- 从标准输入读取）")
	f.StringVar(&file, "file", "", "从本地文件读取写入内容（传 - 从标准输入读取）")
	f.StringVar(&summary, "summary", "", "修改摘要（最多 120 字）")
	f.StringVar(&conflictPolicy, "conflict-policy", "", "Office 在线编辑冲突策略：reject（默认）或 copy（另存副本）")
	return cmd
}

func newFileRollbackCmd() *cobra.Command {
	var (
		targetVersion int
		summary       string
	)
	cmd := &cobra.Command{
		Use:   "rollback <文件ID>",
		Short: "回滚文件到指定历史版本（AI 写入一键撤销）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "文件ID")
			if err != nil {
				return err
			}
			if id <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "文件ID 必须为正整数")
			}
			if targetVersion <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "缺少或无效的 --to（目标历史版本 ID 必须为正整数）")
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			body := map[string]any{
				"id":                id,
				"target_version_id": targetVersion,
			}
			if summary != "" {
				body["summary"] = summary
			}
			var out any
			if err := c.NewPostRequest("/api/file/ai/rollback", body, &out); err != nil {
				return err
			}
			cli.OK("✓ 已将文件 #%d 回滚到版本 #%d", id, targetVersion)
			return cli.Output(out, nil)
		},
	}
	cmd.Flags().IntVar(&targetVersion, "to", 0, "目标历史版本 ID（必填）")
	cmd.Flags().StringVar(&summary, "summary", "", "回滚摘要")
	return cmd
}
