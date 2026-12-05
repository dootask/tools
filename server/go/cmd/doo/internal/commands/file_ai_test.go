package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/dootask/tools/server/go/cmd/doo/internal/cli"
)

// runJSONWithServer 对着指定 mock server 执行命令并返回解析后的 JSON 信封与退出码。
func runJSONWithServer(t *testing.T, serverURL string, args ...string) (map[string]any, int) {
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

func TestFileOutlineAndReadAndAttachment(t *testing.T) {
	var gotPath, gotMethod string
	var gotQuery map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotQuery = map[string]string{}
		for k, vals := range r.URL.Query() {
			if len(vals) > 0 {
				gotQuery[k] = vals[0]
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ret":  1,
			"msg":  "success",
			"data": map[string]any{"echo_path": r.URL.Path},
		})
	}))
	defer srv.Close()

	// outline
	out, code := runJSONWithServer(t, srv.URL, "file", "outline", "88", "--depth", "4")
	if code != 0 || out["ok"] != true {
		t.Fatalf("file outline 失败: %v (exit %d)", out, code)
	}
	if gotMethod != "GET" || gotPath != "/api/file/ai/outline" || gotQuery["id"] != "88" || gotQuery["depth"] != "4" {
		t.Fatalf("outline 请求不符: %s %s %v", gotMethod, gotPath, gotQuery)
	}

	// read with --lines & all filters
	out, code = runJSONWithServer(t, srv.URL, "file", "read", "88",
		"--view", "table",
		"--lines", "10:50",
		"--section", "sec_2",
		"--node", "n_1",
		"--depth", "2",
		"--page", "p_1",
		"--sheet", "Sheet1",
		"--range", "A1:H20",
		"--include-formulas",
		"--slide-from", "1",
		"--slide-to", "5",
		"--offset", "100",
		"--limit", "2000",
		"--history", "12",
	)
	if code != 0 || out["ok"] != true {
		t.Fatalf("file read 失败: %v (exit %d)", out, code)
	}
	wantQuery := map[string]string{
		"id":               "88",
		"view":             "table",
		"start_line":       "10",
		"end_line":         "50",
		"section_id":       "sec_2",
		"node_id":          "n_1",
		"depth":            "2",
		"page_id":          "p_1",
		"sheet":            "Sheet1",
		"range":            "A1:H20",
		"include_formulas": "1",
		"slide_from":       "1",
		"slide_to":         "5",
		"offset":           "100",
		"limit":            "2000",
		"history_id":       "12",
	}
	if gotMethod != "GET" || gotPath != "/api/file/ai/read" {
		t.Fatalf("read 路径不符: %s %s", gotMethod, gotPath)
	}
	for k, want := range wantQuery {
		if gotQuery[k] != want {
			t.Errorf("read query[%s]=%q, 期望 %q", k, gotQuery[k], want)
		}
	}

	// read: --lines 与 --start-line 互斥
	out, code = runJSONWithServer(t, srv.URL, "file", "read", "88", "--lines", "1:10", "--start-line", "2")
	if code != 2 || out["code"] != cli.CodeInvalidArgs {
		t.Fatalf("--lines 与 --start-line 应报 invalid_args，得到 %v (exit %d)", out, code)
	}

	// attachment
	out, code = runJSONWithServer(t, srv.URL, "file", "attachment", "task_file", "305", "--offset", "50", "--limit", "5000")
	if code != 0 || out["ok"] != true {
		t.Fatalf("file attachment 失败: %v (exit %d)", out, code)
	}
	if gotPath != "/api/file/ai/attachment" || gotQuery["entity_type"] != "task_file" || gotQuery["entity_id"] != "305" || gotQuery["offset"] != "50" || gotQuery["limit"] != "5000" {
		t.Fatalf("attachment 请求不符: %s %v", gotPath, gotQuery)
	}

	// attachment invalid type
	out, code = runJSONWithServer(t, srv.URL, "file", "attachment", "unknown", "305")
	if code != 2 || out["code"] != cli.CodeInvalidArgs {
		t.Fatalf("非法附件类型应报 invalid_args，得到 %v (exit %d)", out, code)
	}
}

func TestFilePatchDryRunAndApply(t *testing.T) {
	var gotBody map[string]any
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = nil
		_ = json.Unmarshal(b, &gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ret": 1,
			"msg": "ok",
			"data": map[string]any{
				"file_id":    88,
				"dry_run":    gotBody["dry_run"],
				"version_id": 101,
				"diff":       map[string]any{"added_lines": 2, "removed_lines": 1, "unified": "@@ -1 +1,2 @@"},
			},
		})
	}))
	defer srv.Close()

	opsFile := filepath.Join(t.TempDir(), "ops.json")
	if err := os.WriteFile(opsFile, []byte(`[{"op":"replace","old_text":"old","new_text":"new"}]`), 0600); err != nil {
		t.Fatal(err)
	}

	// --dry-run 应透传给后端 dry_run=true 并拿到真实 diff（而非本地空壳预演）
	out, code := runJSONWithServer(t, srv.URL, "file", "patch", "88",
		"--base", "100",
		"--ops", "@"+opsFile,
		"--summary", "更新段落",
		"--conflict-policy", "copy",
		"--dry-run",
	)
	if code != 0 || out["ok"] != true {
		t.Fatalf("file patch --dry-run 失败: %v (exit %d)", out, code)
	}
	if gotPath != "/api/file/ai/patch" {
		t.Fatalf("期望路径 /api/file/ai/patch，得到 %s", gotPath)
	}
	if gotBody["dry_run"] != true || gotBody["base_version_id"] != float64(100) || gotBody["conflict_policy"] != "copy" || gotBody["summary"] != "更新段落" {
		t.Fatalf("patch body 不符: %v", gotBody)
	}
	data, _ := out["data"].(map[string]any)
	if data["dry_run"] != true || data["diff"] == nil {
		t.Fatalf("期望返回服务端 diff，得到 %v", data)
	}

	// 正式提交
	out, code = runJSONWithServer(t, srv.URL, "file", "patch", "88",
		"--base", "100",
		"--ops", `[{"op":"append","content":"tail"}]`,
	)
	if code != 0 || out["ok"] != true || gotBody["dry_run"] != false {
		t.Fatalf("file patch 正式执行异常: out=%v body=%v (exit %d)", out, gotBody, code)
	}
}

func TestFileWriteRiskConfirmAndServerDryRun(t *testing.T) {
	var hits int
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		b, _ := io.ReadAll(r.Body)
		gotBody = nil
		_ = json.Unmarshal(b, &gotBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ret":  1,
			"msg":  "ok",
			"data": map[string]any{"file_id": 88, "dry_run": gotBody["dry_run"], "version_id": 102},
		})
	}))
	defer srv.Close()

	// 1. 覆盖已有内容（base > 0）未带 --yes 必须 needs_confirm，不能触网
	out, code := runJSONWithServer(t, srv.URL, "file", "write", "88", "--base", "5", "--format", "markdown", "--content", "# 新内容")
	if code != 4 || out["ok"] != false || out["code"] != cli.CodeNeedsConfirm {
		t.Fatalf("覆盖已有文件期望 needs_confirm(4)，得到 %v (exit %d)", out, code)
	}
	if hits != 0 {
		t.Fatalf("needs_confirm 前不应发请求，实际请求次数=%d", hits)
	}

	// 2. --dry-run 跳过 needs_confirm，真实请求服务端 dry_run=true
	out, code = runJSONWithServer(t, srv.URL, "file", "write", "88", "--base", "5", "--format", "markdown", "--content", "# 新内容", "--dry-run")
	if code != 0 || out["ok"] != true || hits != 1 || gotBody["dry_run"] != true {
		t.Fatalf("file write --dry-run 异常: out=%v body=%v hits=%d", out, gotBody, hits)
	}

	// 3. --base 0（写入空白文件）降级为 write，不触发 needs_confirm
	out, code = runJSONWithServer(t, srv.URL, "file", "write", "88", "--base", "0", "--format", "markdown", "--content", "# 首版")
	if code != 0 || out["ok"] != true || hits != 2 || gotBody["base_version_id"] != float64(0) || gotBody["dry_run"] != false {
		t.Fatalf("file write --base 0 异常: out=%v body=%v hits=%d", out, gotBody, hits)
	}

	// 4. --base 5 + --yes 正式写入
	out, code = runJSONWithServer(t, srv.URL, "file", "write", "88", "--base", "5", "--format", "markdown", "--content", "# 覆写", "--yes")
	if code != 0 || out["ok"] != true || hits != 3 || gotBody["dry_run"] != false || gotBody["input_format"] != "markdown" {
		t.Fatalf("file write --yes 异常: out=%v body=%v hits=%d", out, gotBody, hits)
	}
}

func TestFileCreateCompatibilityAndAiCreate(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotMethod = r.Method
		gotBody = nil
		if r.Method == "POST" {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &gotBody)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ret":  1,
			"msg":  "ok",
			"data": map[string]any{"id": 99, "name": "test"},
		})
	}))
	defer srv.Close()

	// 旧用法（无新参数）保持走 /api/file/add
	out, code := runJSONWithServer(t, srv.URL, "file", "create", "目录A", "--type", "folder")
	if code != 0 || out["ok"] != true || gotMethod != "GET" || gotPath != "/api/file/add" {
		t.Fatalf("旧 file create 兼容异常: %s %s out=%v", gotMethod, gotPath, out)
	}

	// folder 不允许传 --content
	out, code = runJSONWithServer(t, srv.URL, "file", "create", "目录A", "--type", "folder", "--content", "x")
	if code != 2 || out["code"] != cli.CodeInvalidArgs {
		t.Fatalf("folder 传 --content 应报 invalid_args，得到 %v", out)
	}

	// 新用法（--name + --content + --format + --ext）走 POST /api/file/ai/create
	out, code = runJSONWithServer(t, srv.URL, "file", "create",
		"--name", "Q4方案",
		"--type", "document",
		"--pid", "12",
		"--ext", "text",
		"--format", "markdown",
		"--content", "# 目标",
		"--summary", "初始草稿",
	)
	if code != 0 || out["ok"] != true || gotMethod != "POST" || gotPath != "/api/file/ai/create" {
		t.Fatalf("AI file create 异常: %s %s out=%v", gotMethod, gotPath, out)
	}
	if gotBody["name"] != "Q4方案" || gotBody["type"] != "document" || gotBody["ext"] != "text" || gotBody["input_format"] != "markdown" || gotBody["content"] != "# 目标" || gotBody["pid"] != float64(12) {
		t.Fatalf("AI file create body 不符: %v", gotBody)
	}
}

func TestFileRollbackAndStructuredErrorPassthrough(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/file/ai/rollback":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":  1,
				"msg":  "还原成功",
				"data": map[string]any{"file_id": body["id"], "restored_from_id": body["target_version_id"], "version_id": 200},
			})
		case "/api/file/ai/patch":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 0,
				"msg": "文件内容已变化，请重新读取最新版本后再修改",
				"data": map[string]any{
					"code":               "version_conflict",
					"current_version_id": 150,
					"base_version_id":    120,
				},
			})
		}
	}))
	defer srv.Close()

	out, code := runJSONWithServer(t, srv.URL, "file", "rollback", "88", "--to", "77", "--summary", "撤销误改")
	if code != 0 || out["ok"] != true {
		t.Fatalf("file rollback 失败: %v (exit %d)", out, code)
	}
	data, _ := out["data"].(map[string]any)
	if data["restored_from_id"] != float64(77) || data["version_id"] != float64(200) {
		t.Fatalf("rollback 返回异常: %v", data)
	}

	// 结构化错误码 + 恢复上下文透传
	out, code = runJSONWithServer(t, srv.URL, "file", "patch", "88", "--base", "120", "--ops", `[{"op":"append","content":"x"}]`)
	if code != 1 || out["ok"] != false || out["code"] != cli.CodeVersionConflict {
		t.Fatalf("期望 version_conflict，得到 %v (exit %d)", out, code)
	}
	errData, _ := out["data"].(map[string]any)
	if errData["current_version_id"] != float64(150) || errData["base_version_id"] != float64(120) {
		t.Fatalf("期望透传 version_conflict 上下文，得到 %v", out["data"])
	}
}

func TestPageEditorStateAndApplyDraft(t *testing.T) {
	var gotDispatch map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/assistant/operation/dispatch":
			gotDispatch = nil
			_ = json.NewDecoder(r.Body).Decode(&gotDispatch)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret":  1,
				"msg":  "success",
				"data": map[string]any{"requestId": "req_123"},
			})
		case "/api/assistant/operation/result":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ret": 1,
				"msg": "success",
				"data": map[string]any{
					"status":  "ready",
					"success": true,
					"result":  map[string]any{"active": true, "dirty": true},
				},
			})
		}
	}))
	defer srv.Close()

	// editor-state
	out, code := runJSONWithServer(t, srv.URL, "page", "editor-state", "--session", "456", "--entity-type", "file", "--entity-id", "88")
	if code != 0 || out["ok"] != true {
		t.Fatalf("page editor-state 失败: %v (exit %d)", out, code)
	}
	if gotDispatch["action"] != "get_editor_state" || gotDispatch["fd"] != float64(456) {
		t.Fatalf("dispatch 不符: %v", gotDispatch)
	}
	payload, _ := gotDispatch["payload"].(map[string]any)
	if payload["entity_type"] != "file" || payload["entity_id"] != float64(88) {
		t.Fatalf("editor-state payload 不符: %v", payload)
	}

	// apply-draft with --review & --reason
	out, code = runJSONWithServer(t, srv.URL, "page", "apply-draft",
		"--session", "456",
		"--entity-type", "file",
		"--entity-id", "88",
		"--mode", "replace_selection",
		"--content", "<p>润色后的内容</p>",
		"--review",
		"--reason", "精简措辞",
	)
	if code != 0 || out["ok"] != true {
		t.Fatalf("page apply-draft 失败: %v (exit %d)", out, code)
	}
	if gotDispatch["action"] != "apply_editor_draft" {
		t.Fatalf("期望 action=apply_editor_draft，得到 %v", gotDispatch["action"])
	}
	payload, _ = gotDispatch["payload"].(map[string]any)
	if payload["mode"] != "replace_selection" || payload["content"] != "<p>润色后的内容</p>" || payload["review"] != true || payload["reason"] != "精简措辞" {
		t.Fatalf("apply-draft payload 不符: %v", payload)
	}

	// office-exec with --params (also verify new commands like excel_pivot_table & office_macro)
	for _, officeCmd := range []string{"excel_format_table", "excel_conditional_format", "excel_filter_sort", "excel_pivot_table", "word_insert_table", "ppt_add_table", "ppt_add_chart", "ppt_manage_slide", "office_macro"} {
		out, code = runJSONWithServer(t, srv.URL, "page", "office-exec", officeCmd,
			"--session", "456",
			"--entity-id", "88",
			"--params", `{"ok":true}`,
		)
		if code != 0 || out["ok"] != true {
			t.Fatalf("page office-exec %s 失败: %v (exit %d)", officeCmd, out, code)
		}
		if gotDispatch["action"] != "exec_office_action" {
			t.Fatalf("期望 action=exec_office_action，得到 %v", gotDispatch["action"])
		}
		payload, _ = gotDispatch["payload"].(map[string]any)
		if payload["cmd"] != officeCmd || payload["entity_id"] != float64(88) {
			t.Fatalf("office-exec payload 不符: %v", payload)
		}
	}

	// office-exec invalid cmd rejected locally
	out, code = runJSONWithServer(t, srv.URL, "page", "office-exec", "drop_database", "--session", "456")
	if code != 2 || out["code"] != cli.CodeInvalidArgs {
		t.Fatalf("未知 office cmd 应报 invalid_args，得到 %v (exit %d)", out, code)
	}
}

func TestMetaIncludesNewFileAndPageCommands(t *testing.T) {
	want := map[string]string{
		"file outline":      cli.RiskRead,
		"file read":         cli.RiskRead,
		"file attachment":   cli.RiskRead,
		"file patch":        cli.RiskWrite,
		"file write":        cli.RiskDanger,
		"file rollback":     cli.RiskWrite,
		"page editor-state": cli.RiskRead,
		"page apply-draft":  cli.RiskWrite,
		"page office-exec":  cli.RiskWrite,
	}
	out, code := runJSON(t, "meta")
	if code != 0 || out["ok"] != true {
		t.Fatalf("meta 失败: %v", out)
	}
	data, _ := out["data"].(map[string]any)
	cmds, _ := data["commands"].([]any)
	got := map[string]string{}
	for _, item := range cmds {
		m, _ := item.(map[string]any)
		cmdName, _ := m["command"].(string)
		risk, _ := m["risk"].(string)
		got[cmdName] = risk
	}
	for name, wantRisk := range want {
		if got[name] != wantRisk {
			t.Errorf("meta[%q].risk=%q, 期望 %q", name, got[name], wantRisk)
		}
	}
}
