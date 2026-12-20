package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryTaskInput struct {
	Action       string         `json:"action" jsonschema:"Operation: list, get, files"`
	TaskID       int            `json:"task_id,omitempty" jsonschema:"Task ID (required for get, files)"`
	ProjectID    int            `json:"project_id,omitempty" jsonschema:"Project ID filter (for action=list)"`
	ParentID     int            `json:"parent_id,omitempty" jsonschema:"Parent task ID (>0 subtasks, -1 top-level only)"`
	Status       string         `json:"status,omitempty" jsonschema:"Status filter: completed, uncompleted, or flow-<id>"`
	Search       string         `json:"search,omitempty" jsonschema:"Keyword filter on task name/description"`
	Tag          string         `json:"tag,omitempty" jsonschema:"Filter by tag name"`
	Archived     string         `json:"archived,omitempty" jsonschema:"Archive filter: no (default), yes, all"`
	AllProject   bool           `json:"all_project,omitempty" jsonschema:"Query across all accessible projects"`
	CustomFields map[string]any `json:"custom_fields,omitempty" jsonschema:"Filter by custom fields (key: field name or ID)"`
	IncludeBody  bool           `json:"include_content,omitempty" jsonschema:"Include full HTML/markdown body for action=get"`
	Page         int            `json:"page,omitempty" jsonschema:"Page number (for action=list)"`
	PageSize     int            `json:"page_size,omitempty" jsonschema:"Page size (for action=list)"`
}

type taskTagInput struct {
	Name  string `json:"name" jsonschema:"Tag name"`
	Color string `json:"color,omitempty" jsonschema:"Tag color hex (e.g. #FF0000)"`
}

type manageTaskInput struct {
	Action       string         `json:"action" jsonschema:"Operation: create, create_subtask, update, move, complete, uncomplete, archive, recover_archive, delete, recover_delete, open_dialog"`
	TaskID       int            `json:"task_id,omitempty" jsonschema:"Task ID (required for all actions except create; for create_subtask this is the parent task ID)"`
	ProjectID    int            `json:"project_id,omitempty" jsonschema:"Project ID (required for create; optional target project for move)"`
	ColumnID     int            `json:"column_id,omitempty" jsonschema:"Kanban column ID (for create or move)"`
	FlowItemID   int            `json:"flow_item_id,omitempty" jsonschema:"Workflow state ID (from query_project action=flows, for update or move)"`
	Name         string         `json:"name,omitempty" jsonschema:"Task title"`
	Content      string         `json:"content,omitempty" jsonschema:"Task body/description"`
	StartAt      string         `json:"start_at,omitempty" jsonschema:"Start time YYYY-MM-DD HH:MM:SS"`
	EndAt        string         `json:"end_at,omitempty" jsonschema:"Due time YYYY-MM-DD HH:MM:SS"`
	Owner        []int          `json:"owner,omitempty" jsonschema:"Owner user IDs"`
	Assist       []int          `json:"assist,omitempty" jsonschema:"Collaborator/assistant user IDs"`
	Color        string         `json:"color,omitempty" jsonschema:"Task color"`
	Tags         []taskTagInput `json:"tags,omitempty" jsonschema:"Task tags list (for action=update)"`
	Visibility   string         `json:"visibility,omitempty" jsonschema:"Task visibility (for action=update)"`
	Completed    *bool          `json:"completed,omitempty" jsonschema:"Optional completion state when moving a task"`
	CustomFields map[string]any `json:"custom_fields,omitempty" jsonschema:"Custom field values (key: field name or ID; pass null value to clear)"`
}

func registerTaskTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_task",
		Description: "Read-only task queries: action=list (supports project, status, search, tag, archived, and custom_fields filters), action=get (full details, optionally with content), action=files (task attachments).",
		Annotations: readOnlyAnnotations("Query Tasks"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryTaskInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			params := map[string]any{}
			if in.ProjectID > 0 {
				params["project_id"] = in.ProjectID
			}
			if in.ParentID != 0 {
				params["parent_id"] = in.ParentID
			}
			if in.Status != "" {
				params["keys[status]"] = in.Status
			}
			if in.Search != "" {
				params["keys[name]"] = in.Search
			}
			if in.Tag != "" {
				params["keys[tag]"] = in.Tag
			}
			if in.Archived != "" {
				params["archived"] = in.Archived
			}
			if in.AllProject {
				params["scope"] = "all_project"
			}
			if len(in.CustomFields) > 0 {
				b, err := json.Marshal(in.CustomFields)
				if err != nil {
					return nil, nil, err
				}
				params["custom_fields"] = string(b)
			}
			if in.Page > 0 {
				params["page"] = in.Page
			}
			if in.PageSize > 0 {
				params["pagesize"] = in.PageSize
			}
			var out any
			if err := client.NewGetRequest("/api/project/task/lists", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=get")
			}
			task, err := client.GetTask(dootask.GetTaskRequest{TaskID: in.TaskID})
			if err != nil {
				return nil, nil, err
			}
			if !in.IncludeBody {
				return jsonResult(task)
			}
			body, _ := client.GetTaskContent(dootask.GetTaskContentRequest{TaskID: in.TaskID})
			return jsonResult(map[string]any{
				"task":    task,
				"content": body,
			})

		case "files":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=files")
			}
			files, err := client.GetTaskFiles(dootask.GetTaskFilesRequest{TaskID: in.TaskID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(files)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, get, files)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_task",
		Description: "Create or modify tasks. Actions: create, create_subtask, update, move (call query_task_fields action=move_preview before cross-project moves), complete, uncomplete, archive, recover_archive, delete, recover_delete, open_dialog.",
		Annotations: writeAnnotations("Manage Tasks", true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageTaskInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "create":
			if in.ProjectID <= 0 || strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("project_id and name are required for action=create")
			}
			params := map[string]any{
				"project_id": in.ProjectID,
				"name":       strings.TrimSpace(in.Name),
			}
			if in.ColumnID > 0 {
				params["column_id"] = in.ColumnID
			}
			if in.Content != "" {
				params["content"] = in.Content
			}
			if len(in.Owner) > 0 {
				params["owner"] = in.Owner
			}
			if in.StartAt != "" || in.EndAt != "" {
				params["times"] = []string{in.StartAt, in.EndAt}
			}
			if len(in.CustomFields) > 0 {
				params["custom_fields"] = in.CustomFields
			}
			var out any
			if err := client.NewPostRequest("/api/project/task/add", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "create_subtask":
			if in.TaskID <= 0 || strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("task_id (parent task ID) and name are required for action=create_subtask")
			}
			out, err := client.CreateSubTask(dootask.CreateSubTaskRequest{
				TaskID: in.TaskID,
				Name:   strings.TrimSpace(in.Name),
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "update":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=update")
			}
			params := map[string]any{"task_id": in.TaskID}
			if strings.TrimSpace(in.Name) != "" {
				params["name"] = strings.TrimSpace(in.Name)
			}
			if in.Content != "" {
				params["content"] = in.Content
			}
			if in.StartAt != "" || in.EndAt != "" {
				params["times"] = []string{in.StartAt, in.EndAt}
			}
			if in.Owner != nil {
				params["owner"] = in.Owner
			}
			if in.Assist != nil {
				params["assist"] = in.Assist
			}
			if in.Color != "" {
				params["color"] = in.Color
			}
			if in.Tags != nil {
				params["task_tag"] = in.Tags
			}
			if in.FlowItemID > 0 {
				params["flow_item_id"] = in.FlowItemID
			}
			if in.Visibility != "" {
				params["visibility"] = in.Visibility
			}
			if len(in.CustomFields) > 0 {
				params["custom_fields"] = in.CustomFields
			}
			if len(params) == 1 {
				return nil, nil, fmt.Errorf("no fields provided to update")
			}
			var out any
			if err := client.NewPostRequest("/api/project/task/update", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "move":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=move")
			}
			projectID := in.ProjectID
			if projectID <= 0 {
				one, err := client.GetTask(dootask.GetTaskRequest{TaskID: in.TaskID})
				if err != nil {
					return nil, nil, err
				}
				projectID = one.ProjectID
			}
			params := map[string]any{
				"task_id":    in.TaskID,
				"project_id": projectID,
			}
			if in.ColumnID > 0 {
				params["column_id"] = in.ColumnID
			}
			if in.FlowItemID > 0 {
				params["flow_item_id"] = in.FlowItemID
			}
			if len(in.Owner) > 0 {
				params["owner"] = in.Owner
			}
			if len(in.Assist) > 0 {
				params["assist"] = in.Assist
			}
			if in.Completed != nil {
				params["completed"] = *in.Completed
			}
			if len(in.CustomFields) > 0 {
				params["custom_fields"] = in.CustomFields
			}
			if err := client.NewPostRequest("/api/project/task/move", params, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"moved": true, "task_id": in.TaskID, "project_id": projectID})

		case "complete":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=complete")
			}
			now := time.Now().Format("2006-01-02 15:04:05")
			if err := client.NewPostRequest("/api/project/task/update", map[string]any{
				"task_id":     in.TaskID,
				"complete_at": now,
			}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"completed": true, "task_id": in.TaskID, "complete_at": now})

		case "uncomplete":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=uncomplete")
			}
			if err := client.NewPostRequest("/api/project/task/update", map[string]any{
				"task_id":     in.TaskID,
				"complete_at": false,
			}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"completed": false, "task_id": in.TaskID})

		case "archive":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=archive")
			}
			if err := client.ArchiveTask(in.TaskID, "add"); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"archived": true, "task_id": in.TaskID})

		case "recover_archive":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=recover_archive")
			}
			if err := client.ArchiveTask(in.TaskID, "recovery"); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"archived": false, "task_id": in.TaskID})

		case "delete":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=delete")
			}
			if err := client.DeleteTask(in.TaskID, "delete"); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"deleted": true, "task_id": in.TaskID})

		case "recover_delete":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=recover_delete")
			}
			if err := client.DeleteTask(in.TaskID, "recovery"); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"recovered": true, "task_id": in.TaskID})

		case "open_dialog":
			if in.TaskID <= 0 {
				return nil, nil, fmt.Errorf("task_id is required for action=open_dialog")
			}
			out, err := client.CreateTaskDialog(dootask.CreateTaskDialogRequest{TaskID: in.TaskID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q", in.Action)
		}
	})
}
