package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryMessageInput struct {
	Action   string `json:"action" jsonschema:"Operation: list, search, get, todolist"`
	DialogID int    `json:"dialog_id,omitempty" jsonschema:"Dialog ID (required for list; optional scope for search)"`
	MsgID    int    `json:"msg_id,omitempty" jsonschema:"Message ID (required for get, todolist; optional cursor for list)"`
	Keyword  string `json:"keyword,omitempty" jsonschema:"Search keyword (required for action=search)"`
	Take     int    `json:"take,omitempty" jsonschema:"Number of messages to fetch (for action=list)"`
}

type manageMessageInput struct {
	Action         string `json:"action" jsonschema:"Operation: send, send_user, send_task_ai, forward, withdraw, toggle_todo, done_todo, remind_todo"`
	DialogID       int    `json:"dialog_id,omitempty" jsonschema:"Target dialog ID (for send, forward)"`
	UserID         int    `json:"user_id,omitempty" jsonschema:"Target user ID (for send_user)"`
	TaskID         int    `json:"task_id,omitempty" jsonschema:"Target task ID (for send_task_ai)"`
	MsgID          int    `json:"msg_id,omitempty" jsonschema:"Message ID (for forward, withdraw, toggle_todo, remind_todo)"`
	TodoID         int    `json:"todo_id,omitempty" jsonschema:"Todo record ID from query_message todolist / query_dialog mytodo (for done_todo)"`
	Text           string `json:"text,omitempty" jsonschema:"Message content (supports markdown)"`
	TextType       string `json:"text_type,omitempty" jsonschema:"Text format: md (default) or text"`
	ReplyID        int    `json:"reply_id,omitempty" jsonschema:"Optional message ID to reply to (for send)"`
	Nickname       string `json:"nickname,omitempty" jsonschema:"Optional AI assistant nickname (for send_task_ai)"`
	TargetUserIDs  []int  `json:"target_user_ids,omitempty" jsonschema:"Target user IDs (for forward, toggle_todo, or remind_todo; defaults to current user for remind_todo)"`
	TargetDialogID int    `json:"target_dialog_id,omitempty" jsonschema:"Target dialog ID (for forward)"`
	RemindAt       string `json:"remind_at,omitempty" jsonschema:"Reminder timestamp YYYY-MM-DD HH:MM:SS (empty to cancel reminder, for remind_todo)"`
}

func registerMessageTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_message",
		Description: "Read-only message queries: action=list (conversation history), action=search (search messages), action=get (message detail), action=todolist (todo items attached to a message).",
		Annotations: readOnlyAnnotations("Query Messages"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryMessageInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=list")
			}
			out, err := client.GetMessageList(dootask.GetMessageListRequest{
				DialogID: in.DialogID,
				MsgID:    in.MsgID,
				Take:     in.Take,
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "search":
			kw := strings.TrimSpace(in.Keyword)
			if kw == "" {
				return nil, nil, fmt.Errorf("keyword is required for action=search")
			}
			out, err := client.SearchMessage(dootask.SearchMessageRequest{
				DialogID: in.DialogID,
				Key:      kw,
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=get")
			}
			out, err := client.GetMessageDetail(dootask.GetMessageRequest{MsgID: in.MsgID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "todolist":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=todolist")
			}
			out, err := client.GetMessageTodoList(dootask.GetMessageRequest{MsgID: in.MsgID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, search, get, todolist)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_message",
		Description: "Send and manage messages & message todos: action=send (to dialog), action=send_user (direct message to user), action=send_task_ai (AI progress update to task dialog), action=forward, action=withdraw, action=toggle_todo, action=done_todo, action=remind_todo.",
		Annotations: writeAnnotations("Send & Manage Messages", true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageMessageInput) (*mcp.CallToolResult, any, error) {
		textType := in.TextType
		if textType == "" {
			textType = "md"
		}
		switch in.Action {
		case "send":
			if in.DialogID <= 0 || strings.TrimSpace(in.Text) == "" {
				return nil, nil, fmt.Errorf("dialog_id and text are required for action=send")
			}
			var resp any
			if err := client.SendMessage(dootask.SendMessageRequest{
				DialogID: in.DialogID,
				Text:     in.Text,
				TextType: textType,
				ReplyID:  in.ReplyID,
			}, &resp); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"sent": true, "dialog_id": in.DialogID, "data": resp})

		case "send_user":
			if in.UserID <= 0 || strings.TrimSpace(in.Text) == "" {
				return nil, nil, fmt.Errorf("user_id and text are required for action=send_user")
			}
			var resp any
			if err := client.SendMessageToUser(dootask.SendMessageToUserRequest{
				UserID:   in.UserID,
				Text:     in.Text,
				TextType: textType,
			}, &resp); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"sent": true, "user_id": in.UserID, "data": resp})

		case "send_task_ai":
			if in.TaskID <= 0 || strings.TrimSpace(in.Text) == "" {
				return nil, nil, fmt.Errorf("task_id and text are required for action=send_task_ai")
			}
			params := map[string]any{
				"task_id":   in.TaskID,
				"text":      in.Text,
				"text_type": textType,
			}
			if strings.TrimSpace(in.Nickname) != "" {
				params["nickname"] = strings.TrimSpace(in.Nickname)
			}
			var out any
			if err := client.NewPostRequest("/api/dialog/msg/send_ai_assistant", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "forward":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=forward")
			}
			var dialogIDs []int
			if in.TargetDialogID > 0 {
				dialogIDs = []int{in.TargetDialogID}
			} else if in.DialogID > 0 {
				dialogIDs = []int{in.DialogID}
			}
			if len(dialogIDs) == 0 && len(in.TargetUserIDs) == 0 {
				return nil, nil, fmt.Errorf("target_dialog_id (or dialog_id) or target_user_ids is required for action=forward")
			}
			if err := client.ForwardMessage(dootask.ForwardMessageRequest{
				MsgID:     in.MsgID,
				DialogIDs: dialogIDs,
				UserIDs:   in.TargetUserIDs,
			}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"forwarded": true, "msg_id": in.MsgID, "dialog_ids": dialogIDs, "user_ids": in.TargetUserIDs})

		case "withdraw":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=withdraw")
			}
			if err := client.WithdrawMessage(dootask.WithdrawMessageRequest{MsgID: in.MsgID}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"withdrawn": true, "msg_id": in.MsgID})

		case "toggle_todo":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=toggle_todo")
			}
			if err := client.ToggleMessageTodo(dootask.ToggleMessageTodoRequest{
				MsgID:   in.MsgID,
				UserIDs: in.TargetUserIDs,
			}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"toggled_todo": true, "msg_id": in.MsgID})

		case "done_todo":
			if in.TodoID <= 0 {
				return nil, nil, fmt.Errorf("todo_id is required for action=done_todo")
			}
			if err := client.MarkMessageDone(dootask.MarkMessageDoneRequest{ID: in.TodoID}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"done": true, "todo_id": in.TodoID})

		case "remind_todo":
			if in.MsgID <= 0 {
				return nil, nil, fmt.Errorf("msg_id is required for action=remind_todo")
			}
			userIDs := in.TargetUserIDs
			if len(userIDs) == 0 {
				me, err := client.GetUserInfo()
				if err != nil {
					return nil, nil, fmt.Errorf("failed to resolve current user for remind_todo (pass target_user_ids explicitly): %w", err)
				}
				userIDs = []int{int(me.UserID)}
			}
			params := map[string]any{
				"msg_id":    in.MsgID,
				"userids":   userIDs,
				"remind_at": in.RemindAt,
			}
			if err := client.NewGetRequest("/api/dialog/msg/todoremind", params, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{
				"updated_reminder": true,
				"msg_id":           in.MsgID,
				"user_ids":         userIDs,
				"remind_at":        in.RemindAt,
			})

		default:
			return nil, nil, fmt.Errorf("unsupported action %q", in.Action)
		}
	})
}
