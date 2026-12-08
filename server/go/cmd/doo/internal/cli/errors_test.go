package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	dootask "github.com/dootask/tools/server/go"
)

func TestClassifyStructuredAPIError(t *testing.T) {
	t.Run("structured code with extra data", func(t *testing.T) {
		apiErr := &dootask.APIError{
			Ret:  0,
			Msg:  "文件内容已变化，请重新读取最新版本后再修改",
			Data: json.RawMessage(`{"code":"version_conflict","current_version_id":42,"base_version_id":40}`),
		}
		got := Classify(apiErr)
		if got.Code != CodeVersionConflict {
			t.Fatalf("期望 code=%q，得到 %q", CodeVersionConflict, got.Code)
		}
		m, ok := got.Data.(map[string]any)
		if !ok {
			t.Fatalf("期望 Data 为 map，得到 %#v", got.Data)
		}
		if _, dup := m["code"]; dup {
			t.Errorf("Data 中不应重复包含 code 字段: %v", m)
		}
		if m["current_version_id"] != float64(42) || m["base_version_id"] != float64(40) {
			t.Errorf("Data 内容不符: %v", m)
		}
	})

	t.Run("structured code without extra data omits Data", func(t *testing.T) {
		apiErr := &dootask.APIError{
			Ret:  0,
			Msg:  "XML 格式不合法",
			Data: json.RawMessage(`{"code":"format_invalid"}`),
		}
		got := Classify(apiErr)
		if got.Code != CodeFormatInvalid {
			t.Fatalf("期望 code=%q，得到 %q", CodeFormatInvalid, got.Code)
		}
		if got.Data != nil {
			t.Fatalf("仅有 code 时 Data 应为 nil，得到 %#v", got.Data)
		}
	})

	t.Run("ret=-1 always maps to auth_required", func(t *testing.T) {
		apiErr := &dootask.APIError{
			Ret:  -1,
			Msg:  "请先登录",
			Data: json.RawMessage(`{"code":"permission_denied"}`),
		}
		got := Classify(apiErr)
		if got.Code != CodeAuthRequired {
			t.Fatalf("ret=-1 应优先返回 auth_required，得到 %q", got.Code)
		}
	})

	t.Run("ret=103 missing_fields maps to missing_required_fields", func(t *testing.T) {
		apiErr := &dootask.APIError{
			Ret:  103,
			Msg:  "请填写目标项目的必填自定义字段",
			Data: json.RawMessage(`{"missing_fields":[{"id":15,"name":"客户等级","type":"select"}]}`),
		}
		got := Classify(apiErr)
		if got.Code != CodeMissingRequiredFields {
			t.Fatalf("期望 code=%q，得到 %q", CodeMissingRequiredFields, got.Code)
		}
		m, ok := got.Data.(map[string]any)
		if !ok || m["missing_fields"] == nil {
			t.Fatalf("期望 Data 包含 missing_fields，得到 %#v", got.Data)
		}
	})

	t.Run("legacy api error without data.code", func(t *testing.T) {
		apiErr := &dootask.APIError{Ret: 0, Msg: "文件不存在"}
		got := Classify(apiErr)
		if got.Code != CodeNotFound || got.Data != nil {
			t.Fatalf("期望 not_found 且 Data=nil，得到 %+v", got)
		}
	})
}

func TestParseLineRange(t *testing.T) {
	cases := []struct {
		spec      string
		wantStart int
		wantEnd   int
		wantErr   bool
	}{
		{"", 0, 0, false},
		{"1:120", 1, 120, false},
		{"10:", 10, 0, false},
		{":50", 0, 50, false},
		{"42", 42, 42, false},
		{" 5 : 15 ", 5, 15, false},
		{":", 0, 0, true},
		{"10:5", 0, 0, true},
		{"0:10", 0, 0, true},
		{"a:b", 0, 0, true},
		{"1:2:3", 0, 0, true},
	}
	for _, c := range cases {
		s, e, err := ParseLineRange(c.spec)
		if c.wantErr {
			if err == nil {
				t.Errorf("ParseLineRange(%q) 期望报错，实际 (%d,%d)", c.spec, s, e)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseLineRange(%q) 意外报错: %v", c.spec, err)
			continue
		}
		if s != c.wantStart || e != c.wantEnd {
			t.Errorf("ParseLineRange(%q)=(%d,%d), 期望 (%d,%d)", c.spec, s, e, c.wantStart, c.wantEnd)
		}
	}
}

func TestReadContentInput(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "sample.md")
	if err := os.WriteFile(tmp, []byte("# 标题\n正文"), 0600); err != nil {
		t.Fatal(err)
	}

	// 直接文本
	txt, ok, err := ReadContentInput("hello", true, "", true)
	if err != nil || !ok || txt != "hello" {
		t.Fatalf("直接文本异常: %q %v %v", txt, ok, err)
	}

	// @file 语法
	txt, ok, err = ReadContentInput("@"+tmp, true, "", true)
	if err != nil || !ok || txt != "# 标题\n正文" {
		t.Fatalf("@file 读取异常: %q %v %v", txt, ok, err)
	}

	// --file 参数
	txt, ok, err = ReadContentInput("", false, tmp, true)
	if err != nil || !ok || txt != "# 标题\n正文" {
		t.Fatalf("--file 读取异常: %q %v %v", txt, ok, err)
	}

	// 显式空串允许（用于清空）
	txt, ok, err = ReadContentInput("", true, "", true)
	if err != nil || !ok || txt != "" {
		t.Fatalf("显式空串异常: %q %v %v", txt, ok, err)
	}

	// 互斥报错
	if _, _, err := ReadContentInput("a", true, tmp, true); err == nil {
		t.Error("同时传 --content 与 --file 应报错")
	}

	// 非必填且未提供
	txt, ok, err = ReadContentInput("", false, "", false)
	if err != nil || ok || txt != "" {
		t.Fatalf("非必填未提供异常: %q %v %v", txt, ok, err)
	}
}
