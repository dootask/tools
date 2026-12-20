package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryDialogInput struct {
	Action    string `json:"action" jsonschema:"Operation: list, search, get, users, unread, inbox, mytodo"`
	DialogID  int    `json:"dialog_id,omitempty" jsonschema:"Dialog ID (required for get, users, unread; optional filter for mytodo)"`
	Keyword   string `json:"keyword,omitempty" jsonschema:"Search keyword (required for action=search)"`
	TimeRange string `json:"time_range,omitempty" jsonschema:"Time range filter (for action=list)"`
	Page      int    `json:"page,omitempty" jsonschema:"Page number (for action=list)"`
	PageSize  int    `json:"page_size,omitempty" jsonschema:"Page size (for action=list)"`
}

type manageDialogInput struct {
	Action     string `json:"action" jsonschema:"Operation: mark_read, create_group, edit_group, add_members, remove_members, exit_group"`
	DialogID   int    `json:"dialog_id,omitempty" jsonschema:"Dialog ID (required for all actions except create_group)"`
	AfterMsgID int    `json:"after_msg_id,omitempty" jsonschema:"Mark read from this message ID onward (optional for action=mark_read)"`
	Name       string `json:"name,omitempty" jsonschema:"Group chat name (for create_group, edit_group)"`
	UserIDs    []int  `json:"user_ids,omitempty" jsonschema:"User IDs (for create_group, add_members, remove_members)"`
}

func registerDialogTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_dialog",
		Description: "Read-only conversation & group queries: action=list, action=search, action=get, action=users (members), action=unread (unread/mention stats), action=inbox (unread/todo dialogs), action=mytodo (my unfinished message todos).",
		Annotations: readOnlyAnnotations("Query Dialogs"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryDialogInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			out, err := client.GetDialogList(dootask.TimeRangeRequest{
				TimeRange: in.TimeRange,
				Page:      in.Page,
				PageSize:  in.PageSize,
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
			out, err := client.SearchDialog(dootask.SearchDialogRequest{Key: kw})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=get")
			}
			out, err := client.GetDialogOne(dootask.GetDialogRequest{DialogID: in.DialogID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "users":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=users")
			}
			out, err := client.GetDialogUser(dootask.GetDialogUserRequest{DialogID: in.DialogID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "unread":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=unread")
			}
			var out any
			if err := client.NewGetRequest("/api/dialog/msg/unread", map[string]any{"dialog_id": in.DialogID}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "inbox":
			var out any
			if err := client.NewGetRequest("/api/dialog/beyond", nil, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "mytodo":
			params := map[string]any{}
			if in.DialogID > 0 {
				params["dialog_id"] = in.DialogID
			}
			var out any
			if err := client.NewGetRequest("/api/dialog/todo", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, search, get, users, unread, inbox, mytodo)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_dialog",
		Description: "Manage dialogs and group chats: action=mark_read, action=create_group, action=edit_group, action=add_members, action=remove_members, action=exit_group.",
		Annotations: writeAnnotations("Manage Dialogs & Groups", true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageDialogInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "mark_read":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=mark_read")
			}
			params := map[string]any{"dialog_id": in.DialogID, "type": "read"}
			if in.AfterMsgID > 0 {
				params["after_msg_id"] = in.AfterMsgID
			}
			if err := client.NewGetRequest("/api/dialog/msg/mark", params, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"marked_read": true, "dialog_id": in.DialogID})

		case "create_group":
			if strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("name is required for action=create_group")
			}
			out, err := client.CreateGroup(dootask.CreateGroupRequest{
				ChatName: strings.TrimSpace(in.Name),
				UserIDs:  in.UserIDs,
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "edit_group":
			if in.DialogID <= 0 || strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("dialog_id and name are required for action=edit_group")
			}
			if err := client.NewGetRequest("/api/dialog/group/edit", map[string]any{
				"dialog_id": in.DialogID,
				"chat_name": strings.TrimSpace(in.Name),
			}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"updated": true, "dialog_id": in.DialogID})

		case "add_members":
			if in.DialogID <= 0 || len(in.UserIDs) == 0 {
				return nil, nil, fmt.Errorf("dialog_id and user_ids are required for action=add_members")
			}
			if err := client.AddGroupUser(dootask.AddGroupUserRequest{
				DialogID: in.DialogID,
				UserIDs:  in.UserIDs,
			}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"added": true, "dialog_id": in.DialogID, "user_ids": in.UserIDs})

		case "remove_members":
			if in.DialogID <= 0 || len(in.UserIDs) == 0 {
				return nil, nil, fmt.Errorf("dialog_id and user_ids are required for action=remove_members")
			}
			if err := client.RemoveGroupUser(dootask.RemoveGroupUserRequest{
				DialogID: in.DialogID,
				UserIDs:  in.UserIDs,
			}); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"removed": true, "dialog_id": in.DialogID, "user_ids": in.UserIDs})

		case "exit_group":
			if in.DialogID <= 0 {
				return nil, nil, fmt.Errorf("dialog_id is required for action=exit_group")
			}
			if err := client.ExitGroup(in.DialogID); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"exited": true, "dialog_id": in.DialogID})

		default:
			return nil, nil, fmt.Errorf("unsupported action %q", in.Action)
		}
	})
}
