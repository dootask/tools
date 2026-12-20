package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryReportInput struct {
	Action     string `json:"action" jsonschema:"Operation: received, my, get, template, unread"`
	ReportID   string `json:"report_id,omitempty" jsonschema:"Report ID or share code (required for action=get)"`
	ReportType string `json:"type,omitempty" jsonschema:"Report type: weekly, daily, or all"`
	Status     string `json:"status,omitempty" jsonschema:"Read status for action=received: read, unread, all"`
	Search     string `json:"search,omitempty" jsonschema:"Keyword filter"`
	Offset     int    `json:"offset,omitempty" jsonschema:"Period offset for action=template (0=current, -1=previous)"`
}

type manageReportInput struct {
	Action    string `json:"action" jsonschema:"Operation: submit, mark_read, mark_unread, share"`
	Title     string `json:"title,omitempty" jsonschema:"Report title (required for action=submit)"`
	Content   string `json:"content,omitempty" jsonschema:"Report content in HTML/Markdown (required for action=submit)"`
	Type      string `json:"type,omitempty" jsonschema:"Report type for action=submit: weekly (default) or daily"`
	Receives  []int  `json:"receives,omitempty" jsonschema:"Recipient user IDs (for action=submit)"`
	ReportIDs []int  `json:"report_ids,omitempty" jsonschema:"Report IDs (required for mark_read, mark_unread, share)"`
	DialogIDs []int  `json:"dialog_ids,omitempty" jsonschema:"Target dialog IDs (for action=share)"`
	UserIDs   []int  `json:"user_ids,omitempty" jsonschema:"Target user IDs (for action=share)"`
	Message   string `json:"message,omitempty" jsonschema:"Optional note when sharing reports"`
}

func registerReportTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_report",
		Description: "Read-only work report queries: action=received (reports received), action=my (reports sent by me), action=get (detail by ID or share code), action=template (auto-generate template from tasks), action=unread (unread count).",
		Annotations: readOnlyAnnotations("Query Work Reports"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryReportInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "received":
			params := map[string]any{}
			if in.ReportType != "" {
				params["keys[type]"] = in.ReportType
			}
			if in.Status != "" {
				params["keys[status]"] = in.Status
			}
			if in.Search != "" {
				params["keys[key]"] = in.Search
			}
			var out any
			if err := client.NewGetRequest("/api/report/receive", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "my":
			params := map[string]any{}
			if in.ReportType != "" {
				params["keys[type]"] = in.ReportType
			}
			if in.Search != "" {
				params["keys[key]"] = in.Search
			}
			var out any
			if err := client.NewGetRequest("/api/report/my", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if strings.TrimSpace(in.ReportID) == "" {
				return nil, nil, fmt.Errorf("report_id is required for action=get")
			}
			var out any
			if err := client.NewGetRequest("/api/report/detail", map[string]any{"id": strings.TrimSpace(in.ReportID)}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "template":
			typ := in.ReportType
			if typ == "" {
				typ = "weekly"
			}
			var out any
			if err := client.NewGetRequest("/api/report/template", map[string]any{
				"type":   typ,
				"offset": in.Offset,
			}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "unread":
			var out any
			if err := client.NewGetRequest("/api/report/unread", nil, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: received, my, get, template, unread)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_report",
		Description: "Submit, mark read/unread, or share work reports: action=submit (use query_report action=template first), action=mark_read, action=mark_unread, action=share.",
		Annotations: writeAnnotations("Manage Work Reports", false),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageReportInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "submit":
			if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Content) == "" {
				return nil, nil, fmt.Errorf("title and content are required for action=submit")
			}
			typ := in.Type
			if typ == "" {
				typ = "weekly"
			}
			body := map[string]any{
				"title":   strings.TrimSpace(in.Title),
				"content": in.Content,
				"type":    typ,
			}
			if len(in.Receives) > 0 {
				body["receives"] = in.Receives
			}
			var out any
			if err := client.NewPostRequest("/api/report/store", body, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "mark_read", "mark_unread":
			if len(in.ReportIDs) == 0 {
				return nil, nil, fmt.Errorf("report_ids is required for action=%s", in.Action)
			}
			markAction := "read"
			if in.Action == "mark_unread" {
				markAction = "unread"
			}
			if err := client.NewGetRequest("/api/report/mark", map[string]any{
				"id":     in.ReportIDs,
				"action": markAction,
			}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"marked": markAction, "report_ids": in.ReportIDs})

		case "share":
			if len(in.ReportIDs) == 0 {
				return nil, nil, fmt.Errorf("report_ids is required for action=share")
			}
			if len(in.DialogIDs) == 0 && len(in.UserIDs) == 0 {
				return nil, nil, fmt.Errorf("at least one of dialog_ids or user_ids is required for action=share")
			}
			params := map[string]any{"id": in.ReportIDs}
			if len(in.DialogIDs) > 0 {
				params["dialogids"] = in.DialogIDs
			}
			if len(in.UserIDs) > 0 {
				params["userids"] = in.UserIDs
			}
			if in.Message != "" {
				params["leave_message"] = in.Message
			}
			if err := client.NewGetRequest("/api/report/share", params, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"shared": true, "report_ids": in.ReportIDs})

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: submit, mark_read, mark_unread, share)", in.Action)
		}
	})
}
