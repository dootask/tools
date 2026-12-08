package commands

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
	"github.com/spf13/cobra"
)

var fieldListCols = []string{"id", "scope", "name", "type", "is_required", "enabled"}

type projectFieldItem struct {
	ID           int            `json:"id"`
	ProjectID    int            `json:"project_id"`
	Scope        string         `json:"scope"`
	Name         string         `json:"name"`
	Type         string         `json:"type"`
	Description  *string        `json:"description"`
	Config       map[string]any `json:"config"`
	DefaultValue any            `json:"default_value"`
	IsRequired   any            `json:"is_required"`
	ShowInCard   any            `json:"show_in_card"`
	ShowInTable  any            `json:"show_in_table"`
	Enabled      any            `json:"enabled"`
}

func newFieldCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "field", Short: "任务自定义字段（全局与项目级）"}
	cmd.AddCommand(
		newFieldListCmd(),
		newFieldUsageCmd(),
		newFieldCreateCmd(),
		newFieldUpdateCmd(),
		newFieldToggleCmd(),
		newFieldDeleteCmd(),
		newFieldMovePreviewCmd(),
	)
	return cmd
}

func newFieldListCmd() *cobra.Command {
	var project int
	var includeDisabled bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "列出自定义字段定义（--project 0 为全局字段，>0 为项目生效的全局+专属字段）",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			params := map[string]any{"project_id": project}
			if includeDisabled {
				params["include_disabled"] = 1
			}
			var out map[string]any
			if err := c.NewGetRequest("/api/project/field/list", params, &out); err != nil {
				return err
			}
			if lists, ok := out["lists"]; ok {
				return cli.Output(lists, fieldListCols)
			}
			return cli.Output(out, fieldListCols)
		},
	}
	f := cmd.Flags()
	f.IntVar(&project, "project", 0, "项目 ID（0=仅全局字段，>0=项目生效字段）")
	f.BoolVar(&includeDisabled, "include-disabled", false, "是否包含项目已停用的全局字段")
	return cmd
}

func newFieldCreateCmd() *cobra.Command {
	var project int
	var name, fieldType, description, options, configJSON, defaultJSON string
	var required, showInCard, showInTable bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "新建自定义字段（--project 0 为全局字段需管理员，>0 为项目专属字段）",
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(name) == "" || strings.TrimSpace(fieldType) == "" {
				return cli.Errorf(cli.CodeInvalidArgs, "--name 与 --type 必填")
			}
			cfg, err := buildFieldConfig(configJSON, options, nil)
			if err != nil {
				return err
			}
			params := map[string]any{
				"project_id":    project,
				"name":          strings.TrimSpace(name),
				"type":          strings.TrimSpace(fieldType),
				"is_required":   boolToInt(required),
				"show_in_card":  boolToInt(showInCard),
				"show_in_table": boolToInt(showInTable),
			}
			if strings.TrimSpace(description) != "" {
				params["description"] = strings.TrimSpace(description)
			}
			if len(cfg) > 0 {
				params["config"] = cfg
			}
			if cmd.Flags().Changed("default") {
				defVal, err := parseJSONValueOrString(defaultJSON)
				if err != nil {
					return cli.Errorf(cli.CodeInvalidArgs, "--default 格式错误: %v", err)
				}
				params["default_value"] = defVal
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out map[string]any
			if err := c.NewPostRequest("/api/project/field/save", params, &out); err != nil {
				return err
			}
			if cli.Opts.JSON {
				return cli.Output(out, nil)
			}
			cli.OK("✓ 已创建自定义字段：%s", strings.TrimSpace(name))
			return nil
		},
	}
	f := cmd.Flags()
	f.IntVar(&project, "project", 0, "项目 ID（0=全局字段需管理员，>0=项目专属字段）")
	f.StringVar(&name, "name", "", "字段名称（必填）")
	f.StringVar(&fieldType, "type", "", "字段类型：text|textarea|number|select|multi_select|date|user|checkbox|url（必填）")
	f.StringVar(&description, "desc", "", "字段说明")
	f.StringVar(&options, "options", "", "单选/多选选项：逗号分隔（如 VIP,普通,潜在）或 JSON 数组")
	f.StringVar(&configJSON, "config", "", `类型配置 JSON，如 {"unit":"小时","precision":1,"min":0}`)
	f.StringVar(&defaultJSON, "default", "", `默认值（JSON 值或文本，如 "today"、true、10）`)
	f.BoolVar(&required, "required", false, "是否必填")
	f.BoolVar(&showInCard, "show-in-card", false, "是否在看板卡片展示")
	f.BoolVar(&showInTable, "show-in-table", true, "是否在表格视图展示")
	return cmd
}

func newFieldUpdateCmd() *cobra.Command {
	var project int
	var name, fieldType, description, options, addOptions, configJSON, defaultJSON string
	var required, showInCard, showInTable bool
	cmd := &cobra.Command{
		Use:   "update <字段ID>",
		Short: "修改自定义字段（仅覆盖指定参数，自动保留其余配置与已有选项 ID）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "字段ID")
			if err != nil {
				return err
			}
			f := cmd.Flags()
			changed := f.Changed("name") || f.Changed("type") || f.Changed("desc") ||
				f.Changed("options") || f.Changed("add-options") || f.Changed("config") ||
				f.Changed("default") || f.Changed("required") || f.Changed("show-in-card") || f.Changed("show-in-table")
			if !changed {
				return cli.Errorf(cli.CodeInvalidArgs, "没有要更新的属性")
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			existing, err := findFieldByID(c, project, id)
			if err != nil {
				return err
			}

			params := map[string]any{
				"id":            existing.ID,
				"project_id":    existing.ProjectID,
				"name":          existing.Name,
				"type":          existing.Type,
				"config":        cloneMap(existing.Config),
				"default_value": existing.DefaultValue,
				"is_required":   boolToInt(toBool(existing.IsRequired)),
				"show_in_card":  boolToInt(toBool(existing.ShowInCard)),
				"show_in_table": boolToInt(toBool(existing.ShowInTable)),
			}
			if existing.Description != nil {
				params["description"] = *existing.Description
			}

			if f.Changed("name") {
				params["name"] = strings.TrimSpace(name)
			}
			if f.Changed("type") {
				params["type"] = strings.TrimSpace(fieldType)
			}
			if f.Changed("desc") {
				params["description"] = strings.TrimSpace(description)
			}
			if f.Changed("required") {
				params["is_required"] = boolToInt(required)
			}
			if f.Changed("show-in-card") {
				params["show_in_card"] = boolToInt(showInCard)
			}
			if f.Changed("show-in-table") {
				params["show_in_table"] = boolToInt(showInTable)
			}
			if f.Changed("default") {
				if strings.TrimSpace(defaultJSON) == "" || strings.TrimSpace(defaultJSON) == "null" {
					params["default_value"] = nil
				} else {
					defVal, err := parseJSONValueOrString(defaultJSON)
					if err != nil {
						return cli.Errorf(cli.CodeInvalidArgs, "--default 格式错误: %v", err)
					}
					params["default_value"] = defVal
				}
			}

			baseCfg := cloneMap(existing.Config)
			if f.Changed("config") {
				parsedCfg, err := parseJSONMap(configJSON, "--config")
				if err != nil {
					return err
				}
				for k, v := range parsedCfg {
					baseCfg[k] = v
				}
			}
			if f.Changed("options") {
				opts, err := parseFieldOptions(options)
				if err != nil {
					return err
				}
				baseCfg["options"] = opts
			}
			if f.Changed("add-options") {
				extra, err := parseFieldOptions(addOptions)
				if err != nil {
					return err
				}
				existingOpts := extractOptionMaps(baseCfg["options"])
				seen := map[string]bool{}
				for _, item := range existingOpts {
					if lbl, ok := item["label"].(string); ok {
						seen[strings.ToLower(strings.TrimSpace(lbl))] = true
					}
				}
				for _, item := range extra {
					lbl, _ := item["label"].(string)
					key := strings.ToLower(strings.TrimSpace(lbl))
					if key != "" && !seen[key] {
						existingOpts = append(existingOpts, item)
						seen[key] = true
					}
				}
				baseCfg["options"] = existingOpts
			}
			params["config"] = baseCfg

			var out map[string]any
			if err := c.NewPostRequest("/api/project/field/save", params, &out); err != nil {
				return err
			}
			if cli.Opts.JSON {
				return cli.Output(out, nil)
			}
			cli.OK("✓ 已更新自定义字段 #%d", id)
			return nil
		},
	}
	f := cmd.Flags()
	f.IntVar(&project, "project", 0, "所属项目 ID（修改项目专属字段时必填，全局字段填 0）")
	f.StringVar(&name, "name", "", "字段名称")
	f.StringVar(&fieldType, "type", "", "字段类型（已有数据时不可改）")
	f.StringVar(&description, "desc", "", "字段说明（空串清空）")
	f.StringVar(&options, "options", "", "全量替换选项：逗号分隔或 JSON 数组")
	f.StringVar(&addOptions, "add-options", "", "追加新选项（保留已有选项 ID）：逗号分隔或 JSON 数组")
	f.StringVar(&configJSON, "config", "", "合并更新的类型配置 JSON")
	f.StringVar(&defaultJSON, "default", "", "默认值（空串或 null 清空）")
	f.BoolVar(&required, "required", false, "是否必填")
	f.BoolVar(&showInCard, "show-in-card", false, "是否在看板卡片展示")
	f.BoolVar(&showInTable, "show-in-table", true, "是否在表格视图展示")
	return cmd
}

func newFieldToggleCmd() *cobra.Command {
	var project int
	var enabled bool
	cmd := &cobra.Command{
		Use:   "toggle <全局字段ID>",
		Short: "在指定项目内启用或停用全局自定义字段",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "字段ID")
			if err != nil {
				return err
			}
			if project <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--project 必填")
			}
			if !cmd.Flags().Changed("enabled") {
				return cli.Errorf(cli.CodeInvalidArgs, "--enabled 必填（true 或 false）")
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out map[string]any
			err = c.NewPostRequest("/api/project/field/toggle", map[string]any{
				"project_id": project,
				"field_id":   id,
				"enabled":    boolToInt(enabled),
			}, &out)
			if err != nil {
				return err
			}
			if cli.Opts.JSON {
				return cli.Output(out, nil)
			}
			action := "停用"
			if enabled {
				action = "启用"
			}
			cli.OK("✓ 已在项目 #%d %s全局字段 #%d", project, action, id)
			return nil
		},
	}
	f := cmd.Flags()
	f.IntVar(&project, "project", 0, "项目 ID（必填）")
	f.BoolVar(&enabled, "enabled", true, "是否启用：true 启用 / false 停用（必填）")
	return cmd
}

func newFieldUsageCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "usage <字段ID>",
		Short: "查询自定义字段使用统计（已填写的任务数等）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "字段ID")
			if err != nil {
				return err
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out map[string]any
			if err := c.NewGetRequest("/api/project/field/usage", map[string]any{"id": id}, &out); err != nil {
				return err
			}
			return cli.Output(out, nil)
		},
	}
}

func newFieldDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <字段ID>",
		Short: "删除自定义字段（危险操作，将清除关联任务该字段数据）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "字段ID")
			if err != nil {
				return err
			}
			summary := fmt.Sprintf("删除自定义字段 #%d（将永久清除关联任务的该字段值）", id)
			if err := cli.Confirm(summary, cli.Target{Type: "field", ID: id}); err != nil {
				return err
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			if err := c.NewPostRequest("/api/project/field/delete", map[string]any{"id": id}, nil); err != nil {
				return err
			}
			cli.OK("✓ 已删除自定义字段 #%d", id)
			return nil
		},
	}
}

func newFieldMovePreviewCmd() *cobra.Command {
	var project int
	cmd := &cobra.Command{
		Use:   "move-preview <任务ID>",
		Short: "跨项目移动/复制自定义字段预检（查看保留、丢弃及目标项目必填字段）",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cli.ParseInt(args[0], "任务ID")
			if err != nil {
				return err
			}
			if project <= 0 {
				return cli.Errorf(cli.CodeInvalidArgs, "--project（目标项目 ID）必填")
			}
			c, err := cli.Opts.Client()
			if err != nil {
				return err
			}
			var out map[string]any
			err = c.NewGetRequest("/api/project/field/move_preview", map[string]any{
				"task_id":           id,
				"target_project_id": project,
			}, &out)
			if err != nil {
				return err
			}
			return cli.Output(out, nil)
		},
	}
	cmd.Flags().IntVar(&project, "project", 0, "目标项目 ID（必填）")
	return cmd
}

// ---------------------------------------------------------------------------
// 辅助：JSON 解析、选项组装、字段查询、任务自定义字段可读翻译
// ---------------------------------------------------------------------------

func parseJSONMap(raw, flagName string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, cli.Errorf(cli.CodeInvalidArgs, "%s 必须是合法的 JSON 对象: %v", flagName, err)
	}
	if m == nil {
		return map[string]any{}, nil
	}
	return m, nil
}

func parseJSONValueOrString(raw string) (any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	var v any
	if err := json.Unmarshal([]byte(trimmed), &v); err == nil {
		return v, nil
	}
	// 非 JSON 字面量（如纯文本或 today）按字符串透传
	return trimmed, nil
}

func parseFieldOptions(raw string) ([]map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, cli.Errorf(cli.CodeInvalidArgs, "选项不能为空")
	}
	if strings.HasPrefix(trimmed, "[") {
		var items []any
		if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
			return nil, cli.Errorf(cli.CodeInvalidArgs, "--options JSON 数组解析失败: %v", err)
		}
		var out []map[string]any
		for _, item := range items {
			switch v := item.(type) {
			case string:
				if lbl := strings.TrimSpace(v); lbl != "" {
					out = append(out, map[string]any{"label": lbl})
				}
			case map[string]any:
				if lbl, ok := v["label"].(string); ok && strings.TrimSpace(lbl) != "" {
					entry := map[string]any{"label": strings.TrimSpace(lbl)}
					if id, ok := v["id"].(string); ok && strings.TrimSpace(id) != "" {
						entry["id"] = strings.TrimSpace(id)
					}
					if color, ok := v["color"].(string); ok && strings.TrimSpace(color) != "" {
						entry["color"] = strings.TrimSpace(color)
					}
					out = append(out, entry)
				}
			}
		}
		if len(out) == 0 {
			return nil, cli.Errorf(cli.CodeInvalidArgs, "请至少提供一个有效选项")
		}
		return out, nil
	}
	var out []map[string]any
	for _, tok := range strings.Split(trimmed, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		label, color, hasColor := strings.Cut(tok, ":")
		label = strings.TrimSpace(label)
		if label == "" {
			continue
		}
		entry := map[string]any{"label": label}
		if hasColor && strings.HasPrefix(strings.TrimSpace(color), "#") {
			entry["color"] = strings.TrimSpace(color)
		}
		out = append(out, entry)
	}
	if len(out) == 0 {
		return nil, cli.Errorf(cli.CodeInvalidArgs, "请至少提供一个有效选项")
	}
	return out, nil
}

func buildFieldConfig(configJSON, options string, base map[string]any) (map[string]any, error) {
	cfg := cloneMap(base)
	if strings.TrimSpace(configJSON) != "" {
		parsed, err := parseJSONMap(configJSON, "--config")
		if err != nil {
			return nil, err
		}
		for k, v := range parsed {
			cfg[k] = v
		}
	}
	if strings.TrimSpace(options) != "" {
		opts, err := parseFieldOptions(options)
		if err != nil {
			return nil, err
		}
		cfg["options"] = opts
	}
	return cfg, nil
}

func findFieldByID(c *dootask.Client, projectID, fieldID int) (*projectFieldItem, error) {
	var resp struct {
		Lists []projectFieldItem `json:"lists"`
	}
	err := c.NewGetRequest("/api/project/field/list", map[string]any{
		"project_id":       projectID,
		"include_disabled": 1,
	}, &resp)
	if err != nil {
		return nil, err
	}
	for i := range resp.Lists {
		if resp.Lists[i].ID == fieldID {
			return &resp.Lists[i], nil
		}
	}
	if projectID == 0 {
		return nil, cli.Errorf(cli.CodeNotFound, "未找到全局字段 #%d（如果是项目专属字段，请加上 --project <项目ID>）", fieldID)
	}
	return nil, cli.Errorf(cli.CodeNotFound, "项目 #%d 中未找到字段 #%d", projectID, fieldID)
}

// enrichTaskCustomFields 为 doo task view 填充人类可读的自定义字段摘要（老版本接口不可用时静默跳过）。
func enrichTaskCustomFields(c *dootask.Client, t *dootask.ProjectTask) {
	if t == nil || t.ParentID != 0 || t.ProjectID <= 0 || len(t.CustomFields) == 0 {
		return
	}
	var resp struct {
		Lists []projectFieldItem `json:"lists"`
	}
	if err := c.NewGetRequest("/api/project/field/list", map[string]any{"project_id": t.ProjectID}, &resp); err != nil {
		return
	}
	if len(resp.Lists) == 0 {
		return
	}
	var details []dootask.TaskFieldDisplay
	for _, f := range resp.Lists {
		raw, ok := t.CustomFields[strconv.Itoa(f.ID)]
		if !ok || raw == nil {
			continue
		}
		details = append(details, dootask.TaskFieldDisplay{
			FieldID: f.ID,
			Name:    f.Name,
			Type:    f.Type,
			Scope:   f.Scope,
			Value:   raw,
			Display: formatFieldDisplay(f, raw),
		})
	}
	if len(details) > 0 {
		t.CustomFieldsDetail = details
	}
}

func formatFieldDisplay(f projectFieldItem, raw any) string {
	switch f.Type {
	case "checkbox":
		if toBool(raw) {
			return "是"
		}
		return "否"
	case "number":
		numStr := fmt.Sprintf("%v", raw)
		if fv, ok := raw.(float64); ok {
			numStr = strconv.FormatFloat(fv, 'f', -1, 64)
		}
		unit, _ := f.Config["unit"].(string)
		unit = strings.TrimSpace(unit)
		if unit == "" {
			return numStr
		}
		if pos, _ := f.Config["unit_position"].(string); pos == "prefix" {
			return unit + numStr
		}
		return numStr + " " + unit
	case "select":
		optID := fmt.Sprintf("%v", raw)
		return lookupOptionLabel(f.Config, optID)
	case "multi_select":
		arr, ok := raw.([]any)
		if !ok {
			return fmt.Sprintf("%v", raw)
		}
		labels := make([]string, 0, len(arr))
		for _, item := range arr {
			labels = append(labels, lookupOptionLabel(f.Config, fmt.Sprintf("%v", item)))
		}
		return strings.Join(labels, "、")
	case "user":
		arr, ok := raw.([]any)
		if !ok {
			return fmt.Sprintf("%v", raw)
		}
		ids := make([]string, 0, len(arr))
		for _, item := range arr {
			if fv, ok := item.(float64); ok {
				ids = append(ids, fmt.Sprintf("#%d", int(fv)))
			} else {
				ids = append(ids, fmt.Sprintf("#%v", item))
			}
		}
		return strings.Join(ids, "、")
	default:
		return fmt.Sprintf("%v", raw)
	}
}

func lookupOptionLabel(cfg map[string]any, optID string) string {
	for _, opt := range extractOptionMaps(cfg["options"]) {
		if id, _ := opt["id"].(string); id == optID {
			if lbl, _ := opt["label"].(string); lbl != "" {
				return lbl
			}
		}
	}
	return optID
}

func extractOptionMaps(raw any) []map[string]any {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(arr))
	for _, item := range arr {
		if m, ok := item.(map[string]any); ok {
			out = append(out, cloneMap(m))
		}
	}
	return out
}

func cloneMap(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func toBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case int:
		return x != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "1" || s == "true" || s == "yes"
	default:
		return false
	}
}
