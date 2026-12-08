package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
)

func runJSONServer(t *testing.T, serverURL string, args ...string) (map[string]any, int) {
	t.Helper()
	t.Setenv("DOO_TOKEN", "test-token")
	t.Setenv("DOO_SERVER", serverURL)
	t.Setenv("HOME", t.TempDir())
	cli.Opts = cli.Options{}
	cli.Current = cli.Invocation{}

	r, w, _ := os.Pipe()
	stdout := os.Stdout
	os.Stdout = w
	root := NewRootCmd()
	root.SetArgs(append(args, "--json"))
	root.SetErr(&bytes.Buffer{})
	err := root.Execute()
	if !cli.Current.Started {
		cli.Opts.JSON = true
	}
	code := cli.Finish(err)
	w.Close()
	os.Stdout = stdout
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(r)

	var out map[string]any
	if jerr := json.Unmarshal(buf.Bytes(), &out); jerr != nil {
		t.Fatalf("输出不是 JSON: %q", buf.String())
	}
	return out, code
}

func TestFieldDeleteNeedsConfirmAndUsageCmd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/project/field/usage" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1, "msg": "success",
				"data": map[string]any{"field_name": "客户等级", "task_count": 7},
			})
			return
		}
		t.Errorf("未确认前不应调用 %s", r.URL.Path)
	}))
	defer srv.Close()

	// 1. 只读查询 field usage
	usageOut, usageCode := runJSONServer(t, srv.URL, "field", "usage", "15")
	if usageCode != 0 || usageOut["ok"] != true {
		t.Fatalf("field usage 失败: %v (exit %d)", usageOut, usageCode)
	}
	usageData, _ := usageOut["data"].(map[string]any)
	if usageData["field_name"] != "客户等级" || usageData["task_count"] != float64(7) {
		t.Fatalf("field usage 数据异常: %v", usageData)
	}

	// 2. 删除字段必须先返回 needs_confirm（且不发任何网络请求）
	out, code := runJSONServer(t, srv.URL, "field", "delete", "15")
	if out["ok"] != false || out["code"] != cli.CodeNeedsConfirm || code != 4 {
		t.Fatalf("期望 needs_confirm，得到 %v (exit %d)", out, code)
	}
	confirm, _ := out["confirm"].(map[string]any)
	summary, _ := confirm["summary"].(string)
	if confirm["command"] != "field delete" || confirm["risk"] != "danger" || !strings.Contains(summary, "#15") {
		t.Fatalf("确认卡信息异常: %v", confirm)
	}
}

func TestFieldDeleteNeedsConfirmOfflineFallback(t *testing.T) {
	out, code := runJSON(t, "field", "delete", "15")
	if out["ok"] != false || out["code"] != cli.CodeNeedsConfirm || code != 4 {
		t.Fatalf("离线时也应返回 needs_confirm，得到 %v (exit %d)", out, code)
	}
}

func TestFieldCreateAndUpdateAddOptions(t *testing.T) {
	var savedBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/project/field/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1, "msg": "success",
				"data": map[string]any{
					"lists": []map[string]any{
						{
							"id": 15, "project_id": 5, "scope": "project",
							"name": "客户等级", "type": "select",
							"config": map[string]any{
								"options": []map[string]any{
									{"id": "opt_vip", "label": "VIP", "color": "#ff4d4f"},
									{"id": "opt_std", "label": "普通", "color": ""},
								},
							},
							"is_required": 1, "show_in_card": 1, "show_in_table": 1, "enabled": 1,
						},
					},
				},
			})
		case "/api/project/field/save":
			raw, _ := io.ReadAll(r.Body)
			savedBody = map[string]any{}
			_ = json.Unmarshal(raw, &savedBody)
			_ = json.NewEncoder(w).Encode(map[string]any{"ret": 1, "msg": "ok", "data": savedBody})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// 1. create with --options shortcut
	out, code := runJSONServer(t, srv.URL, "field", "create", "--project", "5", "--name", "优先级", "--type", "select", "--options", "高:#ff0000,中,低", "--required")
	if code != 0 || out["ok"] != true {
		t.Fatalf("field create 失败: %v (exit %d)", out, code)
	}
	cfg, _ := savedBody["config"].(map[string]any)
	opts, _ := cfg["options"].([]any)
	if len(opts) != 3 {
		t.Fatalf("期望 3 个选项，实际: %v", cfg)
	}
	if savedBody["is_required"] != float64(1) {
		t.Fatalf("期望 is_required=1，实际: %v", savedBody["is_required"])
	}

	// 2. update --add-options 保留原选项 ID 与原有必填/展示配置
	out, code = runJSONServer(t, srv.URL, "field", "update", "15", "--project", "5", "--add-options", "VIP,潜在客户")
	if code != 0 || out["ok"] != true {
		t.Fatalf("field update 失败: %v (exit %d)", out, code)
	}
	cfg, _ = savedBody["config"].(map[string]any)
	opts, _ = cfg["options"].([]any)
	if len(opts) != 3 {
		t.Fatalf("去重追加后应为 3 个选项，实际: %v", opts)
	}
	firstOpt, _ := opts[0].(map[string]any)
	if firstOpt["id"] != "opt_vip" {
		t.Fatalf("原选项 ID 应保留，实际: %v", firstOpt)
	}
	if savedBody["is_required"] != float64(1) || savedBody["show_in_card"] != float64(1) {
		t.Fatalf("未修改的开关应保留，实际: %v", savedBody)
	}
}

func TestTaskViewEnrichesCustomFieldsDetail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/project/task/one":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1, "msg": "success",
				"data": map[string]any{
					"id": 100, "project_id": 5, "parent_id": 0, "name": "对接银行",
					"custom_fields": map[string]any{"15": "opt_vip", "16": 8.5, "17": true},
				},
			})
		case "/api/project/field/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1, "msg": "success",
				"data": map[string]any{
					"lists": []map[string]any{
						{"id": 15, "project_id": 5, "scope": "project", "name": "客户等级", "type": "select", "config": map[string]any{"options": []map[string]any{{"id": "opt_vip", "label": "VIP"}}}},
						{"id": 16, "project_id": 5, "scope": "project", "name": "预估工时", "type": "number", "config": map[string]any{"unit": "小时", "unit_position": "suffix"}},
						{"id": 17, "project_id": 0, "scope": "global", "name": "是否加急", "type": "checkbox", "config": map[string]any{}},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	out, code := runJSONServer(t, srv.URL, "task", "view", "100")
	if code != 0 || out["ok"] != true {
		t.Fatalf("task view 失败: %v", out)
	}
	data, _ := out["data"].(map[string]any)
	details, _ := data["custom_fields_detail"].([]any)
	if len(details) != 3 {
		t.Fatalf("期望 3 条可读字段摘要，实际: %v", data)
	}
	d0, _ := details[0].(map[string]any)
	d1, _ := details[1].(map[string]any)
	d2, _ := details[2].(map[string]any)
	if d0["name"] != "客户等级" || d0["display"] != "VIP" {
		t.Fatalf("单选翻译异常: %v", d0)
	}
	if d1["name"] != "预估工时" || d1["display"] != "8.5 小时" {
		t.Fatalf("数字单位翻译异常: %v", d1)
	}
	if d2["name"] != "是否加急" || d2["display"] != "是" {
		t.Fatalf("复选框翻译异常: %v", d2)
	}
}

func TestTaskMoveMissingRequiredFieldsError(t *testing.T) {
	var gotMethod string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/project/task/move" {
			gotMethod = r.Method
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &gotBody)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 103, "msg": "请填写目标项目的必填自定义字段",
				"data": map[string]any{
					"missing_fields": []map[string]any{{"id": 20, "name": "所属模块", "type": "select"}},
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	out, code := runJSONServer(t, srv.URL, "task", "move", "100", "--project", "8", "--column", "22", "--custom-fields", `{"客户等级":"VIP"}`)
	if gotMethod != http.MethodPost {
		t.Fatalf("task move 应使用 POST，实际 %s", gotMethod)
	}
	if cf, ok := gotBody["custom_fields"].(map[string]any); !ok || cf["客户等级"] != "VIP" {
		t.Fatalf("custom_fields 未正确传递: %v", gotBody)
	}
	if code == 0 || out["code"] != cli.CodeMissingRequiredFields {
		t.Fatalf("期望 missing_required_fields，实际: %v (exit %d)", out, code)
	}
}
