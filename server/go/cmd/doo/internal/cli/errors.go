package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
)

// 错误码固定清单（--json 输出的 code 字段）。新增须同步 doo 规范文档。
const (
	CodeInvalidArgs         = "invalid_args"          // 参数/命令不合法
	CodeAuthRequired        = "auth_required"         // 未登录或 token 失效
	CodePermissionDenied    = "permission_denied"     // 无权限
	CodeNotFound            = "not_found"             // 对象不存在或不可见
	CodeNeedsConfirm        = "needs_confirm"         // 危险操作需确认（见 confirm 字段）
	CodeVersionConflict     = "version_conflict"      // 乐观锁版本冲突（需重新读取最新版本）
	CodePatchNotMatched     = "patch_not_matched"     // 局部修改目标未匹配或匹配不唯一
	CodeOfficeEditingActive = "office_editing_active" // Office 文档正被他人在线编辑
	CodeFormatInvalid       = "format_invalid"        // 内容格式或结构不合法
	CodeUnsupportedType       = "unsupported_type"        // 不支持的文件类型或超限
	CodeMissingRequiredFields = "missing_required_fields" // 缺少必填自定义字段（见 data.missing_fields）
	CodeAPIError              = "api_error"               // 主程序业务错误（message 为原因）
	CodeServerError         = "server_error"          // 主程序 HTTP 非 200
	CodeNetworkError        = "network_error"         // 网络不可达
	CodeTimeout             = "timeout"               // 请求超时
	CodeCancelled           = "cancelled"             // 交互确认时用户取消
	CodeError               = "error"                 // 其他本地错误
)

// Error 带错误码的错误。
type Error struct {
	Code    string
	Message string
	Confirm *ConfirmInfo // 仅 needs_confirm
	Data    any          // 可选结构化错误上下文（如 version_conflict 的 current_version_id）
}

func (e *Error) Error() string { return e.Message }

// Errorf 构造带码错误；支持可选格式化参数。
func Errorf(code, msg string, a ...any) *Error {
	if len(a) > 0 {
		msg = fmt.Sprintf(msg, a...)
	}
	return &Error{Code: code, Message: msg}
}

// Classify 把任意错误归类为错误码。
func Classify(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	if errors.Is(err, ErrNoAuth) {
		return Errorf(CodeAuthRequired, err.Error())
	}
	var apiErr *dootask.APIError
	if errors.As(err, &apiErr) {
		return classifyAPIError(apiErr)
	}
	var httpErr *dootask.HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.StatusCode {
		case 401:
			return Errorf(CodeAuthRequired, err.Error())
		case 403:
			return Errorf(CodePermissionDenied, err.Error())
		case 404:
			return Errorf(CodeNotFound, err.Error())
		}
		return Errorf(CodeServerError, err.Error())
	}
	var tErr *dootask.TransportError
	if errors.As(err, &tErr) {
		if tErr.Timeout() {
			return Errorf(CodeTimeout, err.Error())
		}
		return Errorf(CodeNetworkError, err.Error())
	}
	return Errorf(CodeError, err.Error())
}

// classifyAPIError 优先透传主程序 data.code（如 AI 文件接口的结构化错误码及恢复上下文），
// 再退回按 ret 与文案归类。
func classifyAPIError(apiErr *dootask.APIError) *Error {
	if apiErr.Ret == -1 {
		return Errorf(CodeAuthRequired, apiErr.Error())
	}
	if len(apiErr.Data) > 0 {
		var m map[string]any
		if json.Unmarshal(apiErr.Data, &m) == nil {
			if code, ok := m["code"].(string); ok && strings.TrimSpace(code) != "" {
				delete(m, "code")
				out := &Error{Code: strings.TrimSpace(code), Message: apiErr.Error()}
				if len(m) > 0 {
					out.Data = m
				}
				return out
			}
			// 跨项目移动/复制缺少目标项目必填自定义字段（ret=103）
			if apiErr.Ret == 103 {
				if _, ok := m["missing_fields"]; ok {
					return &Error{Code: CodeMissingRequiredFields, Message: apiErr.Error(), Data: m}
				}
			}
		}
	}
	return Errorf(apiCode(apiErr.Ret, apiErr.Msg), apiErr.Error())
}

// apiCode 按主程序 ret 码与文案归类业务错误。
// ret：-1 未登录/身份失效；-4001 项目、-4002 任务、-4003 对话 不存在或不在成员内。
func apiCode(ret int, msg string) string {
	switch {
	case ret == -1:
		return CodeAuthRequired
	case ret <= -4001 && ret >= -4003:
		return CodeNotFound
	case strings.Contains(msg, "权限") || strings.Contains(msg, "无权"):
		return CodePermissionDenied
	case strings.Contains(msg, "不存在"):
		return CodeNotFound
	}
	return CodeAPIError
}

// exitCodes 进程退出码：0 成功；1 一般错误；2 参数错误；3 未登录；4 需确认。
func exitCodeOf(code string) int {
	switch code {
	case CodeInvalidArgs:
		return 2
	case CodeAuthRequired:
		return 3
	case CodeNeedsConfirm:
		return 4
	}
	return 1
}
