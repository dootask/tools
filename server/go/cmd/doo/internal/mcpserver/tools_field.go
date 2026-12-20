package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryFieldInput struct {
	Action          string `json:"action" jsonschema:"Operation: list, usage, move_preview"`
	ProjectID       int    `json:"project_id,omitempty" jsonschema:"Project ID (0 for global fields only; >0 for active global + project fields)"`
	IncludeDisabled bool   `json:"include_disabled,omitempty" jsonschema:"Include disabled global fields (for action=list with project_id>0)"`
	FieldID         int    `json:"field_id,omitempty" jsonschema:"Custom field ID (required for action=usage)"`
	TaskID          int    `json:"task_id,omitempty" jsonschema:"Task ID (required for action=move_preview)"`
	TargetProjectID int    `json:"target_project_id,omitempty" jsonschema:"Target project ID (required for action=move_preview)"`
}

type manageFieldInput struct {
	Action       string         `json:"action" jsonschema:"Operation: create, update, toggle, delete"`
	FieldID      int            `json:"field_id,omitempty" jsonschema:"Custom field ID (required for update, toggle, delete)"`
	ProjectID    int            `json:"project_id,omitempty" jsonschema:"Project ID (0=global for create/update; >0 target project for create/update/toggle)"`
	Name         string         `json:"name,omitempty" jsonschema:"Field name"`
	Type         string         `json:"type,omitempty" jsonschema:"Field type (required for create; optional for update): text, textarea, number, select, multi_select, date, checkbox, user, url"`
	Description  *string        `json:"description,omitempty" jsonschema:"Field description"`
	Config       map[string]any `json:"config,omitempty" jsonschema:"Field config JSON (e.g. options for select/multi_select, precision/unit for number)"`
	DefaultValue any            `json:"default_value,omitempty" jsonschema:"Default field value"`
	IsRequired   *bool          `json:"is_required,omitempty" jsonschema:"Whether required"`
	ShowInCard   *bool          `json:"show_in_card,omitempty" jsonschema:"Show on kanban card"`
	ShowInTable  *bool          `json:"show_in_table,omitempty" jsonschema:"Show in table view"`
	Enabled      *bool          `json:"enabled,omitempty" jsonschema:"Enable/disable global field in project (required for action=toggle)"`
}

func registerFieldTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_task_fields",
		Description: "Read-only task custom field queries: action=list (global or project fields), action=usage (check how many tasks use a field before deleting), action=move_preview (preview kept/dropped/required fields before moving a task across projects).",
		Annotations: readOnlyAnnotations("Query Task Custom Fields"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryFieldInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			params := map[string]any{"project_id": in.ProjectID}
			if in.IncludeDisabled {
				params["include_disabled"] = 1
			}
			var out any
			if err := client.NewGetRequest("/api/project/field/list", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "usage":
			if in.FieldID <= 0 {
				return nil, nil, fmt.Errorf("field_id is required for action=usage")
			}
			var out any
			if err := client.NewGetRequest("/api/project/field/usage", map[string]any{"id": in.FieldID}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "move_preview":
			if in.TaskID <= 0 || in.TargetProjectID <= 0 {
				return nil, nil, fmt.Errorf("task_id and target_project_id are required for action=move_preview")
			}
			var out any
			if err := client.NewGetRequest("/api/project/field/move_preview", map[string]any{
				"task_id":           in.TaskID,
				"target_project_id": in.TargetProjectID,
			}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, usage, move_preview)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_task_fields",
		Description: "Manage task custom field definitions: action=create, action=update, action=toggle (enable/disable global field in a project), action=delete (DANGEROUS: always call query_task_fields action=usage first).",
		Annotations: writeAnnotations("Manage Task Custom Fields", true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageFieldInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "create":
			if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Type) == "" {
				return nil, nil, fmt.Errorf("name and type are required for action=create")
			}
			params := map[string]any{
				"project_id": in.ProjectID,
				"name":       strings.TrimSpace(in.Name),
				"type":       strings.TrimSpace(in.Type),
			}
			if in.Description != nil {
				params["description"] = *in.Description
			}
			if in.Config != nil {
				params["config"] = in.Config
			}
			if in.DefaultValue != nil {
				params["default_value"] = in.DefaultValue
			}
			if in.IsRequired != nil {
				params["is_required"] = *in.IsRequired
			}
			if in.ShowInCard != nil {
				params["show_in_card"] = *in.ShowInCard
			}
			if in.ShowInTable != nil {
				params["show_in_table"] = *in.ShowInTable
			}
			var out any
			if err := client.NewPostRequest("/api/project/field/save", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "update":
			if in.FieldID <= 0 {
				return nil, nil, fmt.Errorf("field_id is required for action=update")
			}
			params := map[string]any{"id": in.FieldID}

			// /api/project/field/save performs a full overwrite on edit, so fetch the existing
			// field definition first to preserve unspecified attributes (especially type/name/config).
			var listResp struct {
				Lists []struct {
					ID           int            `json:"id"`
					ProjectID    int            `json:"project_id"`
					Name         string         `json:"name"`
					Type         string         `json:"type"`
					Description  *string        `json:"description"`
					Config       map[string]any `json:"config"`
					DefaultValue any            `json:"default_value"`
					IsRequired   any            `json:"is_required"`
					ShowInCard   any            `json:"show_in_card"`
					ShowInTable  any            `json:"show_in_table"`
				} `json:"lists"`
			}
			foundExisting := false
			if err := client.NewGetRequest("/api/project/field/list", map[string]any{
				"project_id":       in.ProjectID,
				"include_disabled": 1,
			}, &listResp); err == nil {
				for _, item := range listResp.Lists {
					if item.ID == in.FieldID {
						foundExisting = true
						params["project_id"] = item.ProjectID
						params["name"] = item.Name
						params["type"] = item.Type
						if item.Description != nil {
							params["description"] = *item.Description
						}
						if item.Config != nil {
							params["config"] = item.Config
						}
						params["default_value"] = item.DefaultValue
						params["is_required"] = item.IsRequired
						params["show_in_card"] = item.ShowInCard
						params["show_in_table"] = item.ShowInTable
						break
					}
				}
			}
			if !foundExisting {
				if in.ProjectID > 0 {
					params["project_id"] = in.ProjectID
				}
				if strings.TrimSpace(in.Type) == "" || strings.TrimSpace(in.Name) == "" {
					if in.ProjectID == 0 {
						return nil, nil, fmt.Errorf("field #%d not found in global fields; for a project field pass project_id (or specify both name and type)", in.FieldID)
					}
					return nil, nil, fmt.Errorf("field #%d not found in project #%d", in.FieldID, in.ProjectID)
				}
			}

			if strings.TrimSpace(in.Name) != "" {
				params["name"] = strings.TrimSpace(in.Name)
			}
			if strings.TrimSpace(in.Type) != "" {
				params["type"] = strings.TrimSpace(in.Type)
			}
			if in.Description != nil {
				params["description"] = *in.Description
			}
			if in.Config != nil {
				params["config"] = in.Config
			}
			if in.DefaultValue != nil {
				params["default_value"] = in.DefaultValue
			}
			if in.IsRequired != nil {
				params["is_required"] = *in.IsRequired
			}
			if in.ShowInCard != nil {
				params["show_in_card"] = *in.ShowInCard
			}
			if in.ShowInTable != nil {
				params["show_in_table"] = *in.ShowInTable
			}
			var out any
			if err := client.NewPostRequest("/api/project/field/save", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "toggle":
			if in.ProjectID <= 0 || in.FieldID <= 0 || in.Enabled == nil {
				return nil, nil, fmt.Errorf("project_id, field_id, and enabled are required for action=toggle")
			}
			if err := client.NewPostRequest("/api/project/field/toggle", map[string]any{
				"project_id": in.ProjectID,
				"field_id":   in.FieldID,
				"enabled":    *in.Enabled,
			}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{
				"toggled":    true,
				"project_id": in.ProjectID,
				"field_id":   in.FieldID,
				"enabled":    *in.Enabled,
			})

		case "delete":
			if in.FieldID <= 0 {
				return nil, nil, fmt.Errorf("field_id is required for action=delete")
			}
			if err := client.NewPostRequest("/api/project/field/delete", map[string]any{"id": in.FieldID}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"deleted": true, "field_id": in.FieldID})

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: create, update, toggle, delete)", in.Action)
		}
	})
}
