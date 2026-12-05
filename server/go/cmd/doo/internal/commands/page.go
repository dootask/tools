package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
	"github.com/spf13/cobra"
)

// 页面操作经主程序常驻 WebSocket（/ws）派发：
// POST assistant/operation/dispatch 拿 requestId → 轮询 GET assistant/operation/result。
// 对调用者表现为一条同步命令。
const (
	pagePollInterval = 200 * time.Millisecond
	pagePollTimeout  = 30 * time.Second
)

func newPageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "page",
		Short: "页面操作（驱动当前用户浏览器，依赖 AI 助手会话）",
		Long:  "通过主程序 WebSocket 向用户浏览器派发页面操作。需 --session <fd>（或环境变量 DOO_SESSION）指定目标会话。",
	}
	cmd.PersistentFlags().Int("session", 0, "目标会话 fd（默认环境变量 DOO_SESSION）")
	cmd.AddCommand(
		newPageContextCmd(),
		newPageActionCmd(),
		newPageElementCmd(),
		newPageEditorStateCmd(),
		newPageApplyDraftCmd(),
		newPageOfficeExecCmd(),
	)
	return cmd
}

// resolveSession 取 --session > env DOO_SESSION。
func resolveSession(cmd *cobra.Command) (int, error) {
	fd, _ := cmd.Flags().GetInt("session")
	if fd <= 0 {
		if env := os.Getenv("DOO_SESSION"); env != "" {
			if n, err := cli.ParseInt(env, "DOO_SESSION"); err == nil {
				fd = n
			}
		}
	}
	if fd <= 0 {
		return 0, fmt.Errorf("缺少会话：请用 --session <fd> 或设置环境变量 DOO_SESSION")
	}
	return fd, nil
}

// dispatchPageOp 派发一次操作并轮询结果，返回 result 字段。
func dispatchPageOp(cmd *cobra.Command, action string, payload map[string]any) (any, error) {
	fd, err := resolveSession(cmd)
	if err != nil {
		return nil, err
	}
	c, err := cli.Opts.Client()
	if err != nil {
		return nil, err
	}

	var disp struct {
		RequestID string `json:"requestId"`
	}
	dispParams := map[string]any{"fd": fd, "action": action}
	if payload != nil {
		dispParams["payload"] = payload
	}
	if err := c.NewPostRequest("/api/assistant/operation/dispatch", dispParams, &disp); err != nil {
		return nil, err
	}
	if disp.RequestID == "" {
		return nil, fmt.Errorf("派发失败：未返回 requestId")
	}

	deadline := time.Now().Add(pagePollTimeout)
	for {
		var res struct {
			Status  string `json:"status"`
			Success bool   `json:"success"`
			Result  any    `json:"result"`
			Error   string `json:"error"`
		}
		err := c.NewGetRequest("/api/assistant/operation/result", map[string]any{"request_id": disp.RequestID}, &res)
		if err != nil {
			return nil, err
		}
		if res.Status == "ready" {
			if !res.Success {
				if res.Error != "" {
					return nil, fmt.Errorf("页面操作失败：%s", res.Error)
				}
				return nil, fmt.Errorf("页面操作失败")
			}
			return res.Result, nil
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("页面操作超时（%s）：浏览器未在限定时间内回包", pagePollTimeout)
		}
		time.Sleep(pagePollInterval)
	}
}

func newPageContextCmd() *cobra.Command {
	var query, container string
	var maxElements, offset, maxVisibleChars int
	var interactiveOnly, noElements, noVisibleText bool
	cmd := &cobra.Command{
		Use:   "context",
		Short: "获取当前页面上下文、可视区域正文、选区与可交互元素",
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := map[string]any{}
			if query != "" {
				payload["query"] = query
			}
			if container != "" {
				payload["container"] = container
			}
			if maxElements > 0 {
				payload["max_elements"] = maxElements
			}
			if offset > 0 {
				payload["offset"] = offset
			}
			if interactiveOnly {
				payload["interactive_only"] = true
			}
			if noElements {
				payload["include_elements"] = false
			}
			if noVisibleText {
				payload["include_visible_text"] = false
			}
			if maxVisibleChars > 0 {
				payload["max_visible_chars"] = maxVisibleChars
			}
			result, err := dispatchPageOp(cmd, "get_page_context", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	f := cmd.Flags()
	f.StringVar(&query, "query", "", "按语义查找相关元素")
	f.StringVar(&container, "container", "", "限定容器")
	f.IntVar(&maxElements, "max-elements", 0, "返回元素上限")
	f.IntVar(&offset, "offset", 0, "元素分页偏移")
	f.BoolVar(&interactiveOnly, "interactive-only", false, "仅可交互元素")
	f.BoolVar(&noElements, "no-elements", false, "不返回元素列表（仍返回当前屏幕可见正文 visible_text 与选区 selection）")
	f.BoolVar(&noVisibleText, "no-visible-text", false, "不采集当前屏幕可见正文")
	f.IntVar(&maxVisibleChars, "max-visible-chars", 0, "可见正文字符上限（默认 6000）")
	return cmd
}

func newPageActionCmd() *cobra.Command {
	var paramsJSON string
	cmd := &cobra.Command{
		Use:   "action <名称>",
		Short: "执行一个业务页面操作",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := map[string]any{"name": args[0]}
			if paramsJSON != "" {
				var params map[string]any
				if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
					return fmt.Errorf("--params 不是合法 JSON：%w", err)
				}
				payload["params"] = params
			}
			result, err := dispatchPageOp(cmd, "execute_action", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	cmd.Flags().StringVar(&paramsJSON, "params", "", "操作参数（JSON 对象）")
	return cmd
}

func newPageElementCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "element <元素UID> <动作> [值]",
		Short: "对页面元素执行动作（如 click、fill）",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := map[string]any{
				"element_uid": args[0],
				"action":      args[1],
			}
			if len(args) == 3 {
				payload["value"] = args[2]
			}
			result, err := dispatchPageOp(cmd, "execute_element_action", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	return cmd
}

var (
	pageEditorEntityTypes = []string{"file", "report", "task"}
	pageDraftApplyModes   = []string{"replace", "append", "replace_selection"}
)

func newPageEditorStateCmd() *cobra.Command {
	var entityType string
	var entityID int
	cmd := &cobra.Command{
		Use:   "editor-state",
		Short: "获取当前活跃编辑器状态（未保存状态、选区文本与草稿摘要）",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			payload := map[string]any{}
			if entityType != "" {
				if !containsStr(pageEditorEntityTypes, entityType) {
					return cli.Errorf(cli.CodeInvalidArgs, "--entity-type 只能是：file / report / task")
				}
				payload["entity_type"] = entityType
			}
			if cmd.Flags().Changed("entity-id") {
				if entityID <= 0 {
					return cli.Errorf(cli.CodeInvalidArgs, "--entity-id 必须为正整数")
				}
				payload["entity_id"] = entityID
			}
			result, err := dispatchPageOp(cmd, "get_editor_state", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	f := cmd.Flags()
	f.StringVar(&entityType, "entity-type", "", "限定实体类型：file/report/task")
	f.IntVar(&entityID, "entity-id", 0, "限定实体 ID")
	return cmd
}

func newPageApplyDraftCmd() *cobra.Command {
	var (
		entityType string
		entityID   int
		content    string
		file       string
		mode       string
		review     bool
		reason     string
	)
	cmd := &cobra.Command{
		Use:   "apply-draft",
		Short: "将修改直接写入当前浏览器编辑器缓冲区（不落盘，支持原地红绿 Diff 审阅）",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if entityType != "" && !containsStr(pageEditorEntityTypes, entityType) {
				return cli.Errorf(cli.CodeInvalidArgs, "--entity-type 只能是：file / report / task")
			}
			if cmd.Flags().Changed("entity-id") && entityID <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--entity-id 必须为正整数")
			}
			if !containsStr(pageDraftApplyModes, mode) {
				return cli.Errorf(cli.CodeInvalidArgs, "--mode 只能是：replace / append / replace_selection")
			}
			text, _, err := cli.ReadContentInput(content, cmd.Flags().Changed("content"), file, true)
			if err != nil {
				return err
			}

			payload := map[string]any{
				"content": text,
				"mode":    mode,
			}
			if entityType != "" {
				payload["entity_type"] = entityType
			}
			if entityID > 0 {
				payload["entity_id"] = entityID
			}
			if cmd.Flags().Changed("review") {
				payload["review"] = review
			}
			if reason != "" {
				payload["reason"] = reason
			}

			result, err := dispatchPageOp(cmd, "apply_editor_draft", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	f := cmd.Flags()
	f.StringVar(&content, "content", "", "写入编辑器的内容（支持 @文件路径 或 @- 从标准输入读取）")
	f.StringVar(&file, "file", "", "从本地文件读取内容（传 - 从标准输入读取）")
	f.StringVar(&entityType, "entity-type", "", "限定实体类型：file/report/task")
	f.IntVar(&entityID, "entity-id", 0, "限定实体 ID")
	f.StringVar(&mode, "mode", "replace", "写入方式：replace（覆盖）/ append（追加）/ replace_selection（替换选区）")
	f.BoolVar(&review, "review", false, "在富文本编辑器内以红绿 Inline Diff 审阅态呈现")
	f.StringVar(&reason, "reason", "", "审阅修改说明（配合 --review 展示）")
	return cmd
}

var pageOfficeCommands = []string{
	"get_state",
	"replace_selection",
	"insert_text",
	"style_selection",
	"add_comment",
	"word_insert_table",
	"word_paragraph_style",
	"word_insert_page",
	"word_insert_image",
	"word_insert_form",
	"excel_set_cells",
	"excel_format_table",
	"excel_add_chart",
	"excel_conditional_format",
	"excel_filter_sort",
	"excel_pivot_table",
	"ppt_add_slide",
	"ppt_update_slide",
	"ppt_add_table",
	"ppt_add_chart",
	"ppt_manage_slide",
	"ppt_insert_image",
	"ppt_generate_deck",
	"office_macro",
}

func newPageOfficeExecCmd() *cobra.Command {
	var (
		entityID   int
		paramsJSON string
	)
	cmd := &cobra.Command{
		Use:   "office-exec <cmd>",
		Short: "在当前打开的 OnlyOffice 协同编辑器内直接执行原地操作（美化、条件格式、透视表、图表、PPT、宏等）",
		Long: `在用户当前浏览器打开的 OnlyOffice（Word/Excel/PPT）协同会话内实时执行原地操作，支持原生 Ctrl+Z 撤销，无需先关闭编辑器：

支持的 <cmd> 与 --params 示例：
  [通用 / Word]
  1. style_selection         美化 Word 选区/段落或 Excel 单元格区域
     - Word:  --params '{"bold":true,"color":"#1D4ED8","highlight":"yellow","font_size":14,"align":"center","search":"可选关键词"}'
     - Excel: --params '{"range":"A1:D1","bold":true,"fill_color":"#2F5597","font_color":"#FFFFFF","align":"center","auto_fit":true}'
  2. replace_selection       替换当前选区（Word 支持 review=true 临时开启修订模式）
     - --params '{"text":"改写后的内容","review":true}' 或 '{"html":"<p><b>重点</b>内容</p>"}'
  3. insert_text             在当前光标处插入或在 Word 末尾追加段落（append=true）
     - --params '{"text":"新增总结段落","append":true}'
  4. add_comment             在 Word 选区/匹配词或 Excel 单元格添加审阅批注
     - --params '{"text":"建议补充具体时间节点","author":"DooTask AI","search":"可选关键词"}'
  5. word_insert_table       在 Word 末尾插入带表头配色和边框的原生表格
     - --params '{"headers":["阶段","里程碑","负责人"],"rows":[["Q3","上线","张三"]],"scheme":"blue|green|orange|gray"}'
  6. word_paragraph_style    设置 Word 段落对齐、行距、段前段后间距、首行缩进
     - --params '{"search":"可选关键词","align":"both","line_spacing":1.5,"space_after":8,"first_line_indent":24}'
  7. word_insert_page        在 Word 插入分页符、空白页或脚注
     - --params '{"mode":"page_break|blank_page|footnote","position":"end|current|start","text":"脚注或新页内容"}'
  8. word_insert_image       在 Word 插入图片与居中图注（支持站内路径、https URL 或 data:image）
     - --params '{"url":"https://.../chart.png","width_cm":13,"height_cm":7.5,"caption":"图 1 架构示意图"}'
  9. word_insert_form        在 Word 生成带交互表单控件（文本框/多行/下拉/复选框/日期）的可填写模板或合同
     - --params '{"title":"设备领用申请单","subtitle":"填写后提交行政备案","fields":[{"type":"heading","label":"基本信息"},{"type":"text","label":"申请人","required":true},{"type":"dropdown","label":"部门","options":["研发部","产品部"]},{"type":"checkbox","label":"领用类型","options":["笔记本","显示器"]},{"type":"date","label":"领用日期"},{"type":"multiline","label":"用途说明"}]}'

  [Excel 分析与美化]
 10. excel_set_cells         在活跃工作表实时写入单元格或公式（自动重算）
     - --params '{"cells":{"A5":"合计","B5":"=SUM(B2:B4)"},"sheet":"可选表名"}'
 11. excel_format_table      一键美化 Excel 数据表（表头配色、斑马纹、边框、数字右对齐、自动列宽）
     - --params '{"range":"可选A1:D10","scheme":"blue|green|orange|gray|red","header":true,"borders":true,"zebra":true,"auto_fit":true}'
 12. excel_add_chart         基于选区或已用数据区直接插入原生图表（不遮挡原数据表）
     - --params '{"range":"可选A1:C5","chart_type":"bar|barStacked|horizontalBar|lineNormal|pie|doughnut|area|scatter","title":"销售趋势"}'
 13. excel_conditional_format 条件格式（色阶/数据条/图标集/阈值/Top10/高于均值/重复值/异常值/清除）
     - --params '{"range":"B2:D10","type":"color_scale|data_bars|icon_set|cell_value|top10|above_average|duplicates|unique|anomalies|clear","operator":"gt|lt|gte|lte|eq|between","value1":1000,"fill_color":"#FEF08A","rank":5}'
 14. excel_filter_sort       自动筛选或单列/多列排序（支持传表头列名或1起始列号）
     - 排序: --params '{"action":"sort","range":"可选A1:D10","header":true,"by":"Q3营收","order":"desc"}'（多列用 "keys":[{"by":"部门","order":"asc"},{"by":"营收","order":"desc"}]）
     - 筛选: --params '{"action":"auto_filter","range":"可选A1:D10","field":"可选列名或列号","criteria1":">1000"}'
 15. excel_pivot_table       在新工作表生成原生数据透视表
     - --params '{"range":"可选A1:D20","sheet_name":"区域汇总透视表","rows":["大区"],"columns":["可选季度"],"values":["营收"]}'

  [PPT 演示文稿]
 16. ppt_generate_deck       按内置主题或自定义色板一次性生成整套多页 PPT（封面/目录/要点/双栏/KPI指标卡/总结）
     - 预设 theme：modern|corporate|minimal|dark|warm|violet|crimson；也可传 palette 按行业/品牌自由配色（如 {"accent":"#0F766E","bg":"#F0FDFA","cover_bg":["#134E4A","#0F766E"]}，只传 accent 也能自动推导协调渐变与浅底）
     - --params '{"theme":"modern","palette":{"accent":"#0F766E"},"replace_existing":true,"slides":[{"layout":"cover","title":"Q3 产品复盘","subtitle":"核心成果与 Q4 规划","footer":"产品团队 · 2026"},{"layout":"toc","title":"汇报目录","bullets":["核心指标达成","重点项目进展","问题与改进","Q4 行动计划"]},{"layout":"metrics","title":"Q3 核心数据","metrics":[{"value":"+32%","label":"活跃用户","note":"环比提升"},{"value":"99.95%","label":"服务可用性","note":"零 P0 故障"}]},{"layout":"two_column","title":"进展与挑战","left_title":"已完成","left_bullets":["全格式 AI 编辑上线"],"right_title":"待攻坚","right_bullets":["移动端离线同步"]},{"layout":"summary","title":"感谢聆听","subtitle":"欢迎交流与指正"}]}'
 17. ppt_add_slide           在当前 PPT 新增一页并写入标题与要点
     - --params '{"title":"Q4 核心结论","bullets":["营收同比增长 28%","毛利率提升 3.2pp"]}'
 18. ppt_update_slide        在当前（或指定）PPT 页面替换文本或添加提示框
     - --params '{"slide_number":2,"replacements":[{"find":"旧文案","replace":"新文案"}],"add_text":"可选高亮提示框"}'
 19. ppt_add_table           在当前（或指定）PPT 页面插入美化表格
     - --params '{"slide_number":2,"headers":["指标","Q3","Q4"],"rows":[["营收","1200万","1680万"]],"scheme":"blue"}'
 20. ppt_add_chart           在当前（或指定）PPT 页面插入原生图表
     - --params '{"slide_number":2,"chart_type":"bar|lineNormal|pie|doughnut","title":"趋势","categories":["Q1","Q2","Q3"],"series":["营收"],"data":[[120,160,210]]}'
 21. ppt_insert_image        在当前（或指定）PPT 页面插入图片（placement: center|left|right|full 或 x_cm/y_cm/w_cm/h_cm）
     - --params '{"slide_number":2,"url":"https://.../demo.png","placement":"right"}'
 22. ppt_manage_slide        复制、删除幻灯片或设置纯色/渐变背景
     - --params '{"action":"duplicate|delete|set_background","slide_number":2,"color":"#0F172A","gradient_colors":["#EFF6FF","#DBEAFE"]}'

  [万能沙箱兜底]
 23. office_macro            执行 OnlyOffice Document/Spreadsheet/Presentation API JS 脚本（仅限隔离沙箱 Api 对象，支持 Ctrl+Z）
     - 仅在以上专用命令无法满足长尾需求时使用；若报错请根据错误信息修正代码重试
     - --params '{"code":"let ws = Api.GetActiveSheet(); ws.GetRange(\"A1:D1\").SetFontSize(13); return ws.GetName();"}'`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			officeCmd := args[0]
			if !containsStr(pageOfficeCommands, officeCmd) {
				return cli.Errorf(cli.CodeInvalidArgs, "不支持的 Office 命令 %q，可选：%v", officeCmd, pageOfficeCommands)
			}
			if cmd.Flags().Changed("entity-id") && entityID <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--entity-id 必须为正整数")
			}
			payload := map[string]any{
				"cmd": officeCmd,
			}
			if entityID > 0 {
				payload["entity_id"] = entityID
			}
			if paramsJSON != "" {
				var params map[string]any
				if err := json.Unmarshal([]byte(paramsJSON), &params); err != nil {
					return cli.Errorf(cli.CodeInvalidArgs, "--params 不是合法 JSON 对象：%v", err)
				}
				payload["params"] = params
			}
			result, err := dispatchPageOp(cmd, "exec_office_action", payload)
			if err != nil {
				return err
			}
			return cli.Output(result, nil)
		},
	}
	f := cmd.Flags()
	f.IntVar(&entityID, "entity-id", 0, "限定目标文件 ID（可选，默认当前活跃的 Office 文件）")
	f.StringVar(&paramsJSON, "params", "", "命令参数（JSON 对象）")
	return cmd
}
