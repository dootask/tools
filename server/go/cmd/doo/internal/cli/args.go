package cli

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ParseInt 解析单个整型位置参数。
func ParseInt(s, name string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的%s: %q", name, s))
	}
	return n, nil
}

// ReadStringOrFile 读取直接文本或 @path / @-（从本地文件或 stdin 读取）。
func ReadStringOrFile(val, flagName string) (string, error) {
	if strings.HasPrefix(val, "@") {
		target := strings.TrimPrefix(val, "@")
		if target == "" {
			return "", Errorf(CodeInvalidArgs, fmt.Sprintf("%s 的 @ 后缺少文件路径", flagName))
		}
		if target == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return "", fmt.Errorf("从标准输入读取 %s 失败：%w", flagName, err)
			}
			return string(b), nil
		}
		b, err := os.ReadFile(target)
		if err != nil {
			return "", fmt.Errorf("读取文件 %q 失败：%w", target, err)
		}
		return string(b), nil
	}
	return val, nil
}

// ReadContentInput 解析 --content（支持直接文本、@path、@-）或 --file（本地文件路径），二者互斥。
// required=true 时要求至少提供其一；required=false 时未提供返回 provided=false。
func ReadContentInput(content string, contentChanged bool, filePath string, required bool) (text string, provided bool, err error) {
	hasContent := contentChanged || content != ""
	hasFile := filePath != ""
	if hasContent && hasFile {
		return "", false, Errorf(CodeInvalidArgs, "--content 与 --file 只能二选一")
	}
	if !hasContent && !hasFile {
		if required {
			return "", false, Errorf(CodeInvalidArgs, "请二选一提供内容：--content 或 --file")
		}
		return "", false, nil
	}
	if hasFile {
		if filePath == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return "", false, fmt.Errorf("从标准输入读取内容失败：%w", err)
			}
			return string(b), true, nil
		}
		b, err := os.ReadFile(filePath)
		if err != nil {
			return "", false, fmt.Errorf("读取文件失败：%w", err)
		}
		return string(b), true, nil
	}
	text, err = ReadStringOrFile(content, "--content")
	if err != nil {
		return "", false, err
	}
	return text, true, nil
}

// ParseLineRange 解析 "start:end"、"start:"、":end" 或单行号 "n"（1-based）。
func ParseLineRange(spec string) (startLine, endLine int, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return 0, 0, nil
	}
	if !strings.Contains(spec, ":") {
		n, perr := ParseInt(spec, "行号")
		if perr != nil || n <= 0 {
			return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的 --lines 参数: %q（格式应为 start:end，如 1:120）", spec))
		}
		return n, n, nil
	}
	parts := strings.Split(spec, ":")
	if len(parts) != 2 {
		return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的 --lines 参数: %q（格式应为 start:end，如 1:120）", spec))
	}
	if s := strings.TrimSpace(parts[0]); s != "" {
		n, perr := ParseInt(s, "起始行")
		if perr != nil || n <= 0 {
			return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的起始行: %q", s))
		}
		startLine = n
	}
	if e := strings.TrimSpace(parts[1]); e != "" {
		n, perr := ParseInt(e, "结束行")
		if perr != nil || n <= 0 {
			return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的结束行: %q", e))
		}
		endLine = n
	}
	if startLine == 0 && endLine == 0 {
		return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的 --lines 参数: %q", spec))
	}
	if startLine > 0 && endLine > 0 && endLine < startLine {
		return 0, 0, Errorf(CodeInvalidArgs, fmt.Sprintf("结束行(%d)不能小于起始行(%d)", endLine, startLine))
	}
	return startLine, endLine, nil
}

// ParseIDList 把 "1,2,3" 解析为 []int；空串返回 nil。
func ParseIDList(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, Errorf(CodeInvalidArgs, fmt.Sprintf("无效的 ID 列表项: %q", p))
		}
		out = append(out, n)
	}
	return out, nil
}

// BuildTimes 把开始/结束时间拼成 SDK 的 Times 切片。
// 都为空返回 nil；只给其一时另一位置留空字符串。
func BuildTimes(start, end string) []string {
	start, end = strings.TrimSpace(start), strings.TrimSpace(end)
	if start == "" && end == "" {
		return nil
	}
	return []string{start, end}
}
