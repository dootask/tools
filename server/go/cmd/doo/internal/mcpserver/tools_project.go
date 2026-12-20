package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryProjectInput struct {
	Action    string `json:"action" jsonschema:"Operation: list, get, columns, tags, flows"`
	ProjectID int    `json:"project_id,omitempty" jsonschema:"Project ID (required for get, columns, tags, flows)"`
	Search    string `json:"search,omitempty" jsonschema:"Filter projects by name (for action=list)"`
	Archived  string `json:"archived,omitempty" jsonschema:"Archive filter for action=list: no (default), yes, all"`
	Page      int    `json:"page,omitempty" jsonschema:"Page number (for action=list)"`
	PageSize  int    `json:"page_size,omitempty" jsonschema:"Page size (for action=list)"`
}

type manageProjectInput struct {
	Action      string `json:"action" jsonschema:"Operation: create, update, create_column, update_column, delete_column, create_tag, update_tag, delete_tag"`
	ProjectID   int    `json:"project_id,omitempty" jsonschema:"Project ID (required for update, create_column, create_tag, update_tag)"`
	ColumnID    int    `json:"column_id,omitempty" jsonschema:"Kanban column ID (required for update_column, delete_column)"`
	TagID       int    `json:"tag_id,omitempty" jsonschema:"Tag ID (required for update_tag, delete_tag)"`
	Name        string `json:"name,omitempty" jsonschema:"Project, column, or tag name"`
	Desc        string `json:"desc,omitempty" jsonschema:"Project description (for create/update)"`
	Columns     string `json:"columns,omitempty" jsonschema:"Initial kanban column names, comma-separated (for action=create)"`
	Flow        string `json:"flow,omitempty" jsonschema:"Workflow setting (open/close) for action=create"`
	Color       string `json:"color,omitempty" jsonschema:"Color hex (for column or tag, e.g. #FF0000)"`
	ArchiveDays *int   `json:"archive_days,omitempty" jsonschema:"Auto-archive days for project update"`
}

func registerProjectTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_project",
		Description: "Read-only project queries: action=list (accessible projects), action=get (project details with columns & members), action=columns (kanban columns), action=tags (project task tags), action=flows (workflow states).",
		Annotations: readOnlyAnnotations("Query Projects"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryProjectInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			params := map[string]any{"type": "all"}
			if in.Archived != "" {
				params["archived"] = in.Archived
			}
			if strings.TrimSpace(in.Search) != "" {
				params["keys[name]"] = strings.TrimSpace(in.Search)
			}
			if in.Page > 0 {
				params["page"] = in.Page
			}
			if in.PageSize > 0 {
				params["pagesize"] = in.PageSize
			}
			var out any
			if err := client.NewGetRequest("/api/project/lists", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if in.ProjectID <= 0 {
				return nil, nil, fmt.Errorf("project_id is required for action=get")
			}
			out, err := client.GetProject(dootask.GetProjectRequest{ProjectID: in.ProjectID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "columns":
			if in.ProjectID <= 0 {
				return nil, nil, fmt.Errorf("project_id is required for action=columns")
			}
			out, err := client.GetColumnList(dootask.GetColumnListRequest{ProjectID: in.ProjectID})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "tags":
			if in.ProjectID <= 0 {
				return nil, nil, fmt.Errorf("project_id is required for action=tags")
			}
			var out any
			if err := client.NewGetRequest("/api/project/tag/list", map[string]any{"project_id": in.ProjectID}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "flows":
			if in.ProjectID <= 0 {
				return nil, nil, fmt.Errorf("project_id is required for action=flows")
			}
			var out any
			if err := client.NewGetRequest("/api/project/flow/list", map[string]any{"project_id": in.ProjectID}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, get, columns, tags, flows)", in.Action)
		}
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "manage_project",
		Description: "Create or update projects, kanban columns, and project tags. Actions: create, update, create_column, update_column, delete_column, create_tag, update_tag, delete_tag.",
		Annotations: writeAnnotations("Manage Projects", true),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in manageProjectInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "create":
			if strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("name is required for action=create")
			}
			out, err := client.CreateProject(dootask.CreateProjectRequest{
				Name:    strings.TrimSpace(in.Name),
				Desc:    in.Desc,
				Columns: in.Columns,
				Flow:    in.Flow,
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "update":
			if in.ProjectID <= 0 {
				return nil, nil, fmt.Errorf("project_id is required for action=update")
			}
			name := strings.TrimSpace(in.Name)
			if name == "" {
				existing, err := client.GetProject(dootask.GetProjectRequest{ProjectID: in.ProjectID})
				if err != nil {
					return nil, nil, err
				}
				name = existing.Name
			}
			params := map[string]any{
				"project_id": in.ProjectID,
				"name":       name,
			}
			if in.Desc != "" {
				params["desc"] = in.Desc
			}
			if in.ArchiveDays != nil {
				params["archive_days"] = *in.ArchiveDays
			}
			var out any
			if err := client.NewGetRequest("/api/project/update", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "create_column":
			if in.ProjectID <= 0 || strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("project_id and name are required for action=create_column")
			}
			out, err := client.CreateColumn(dootask.CreateColumnRequest{
				ProjectID: in.ProjectID,
				Name:      strings.TrimSpace(in.Name),
			})
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "update_column":
			if in.ColumnID <= 0 {
				return nil, nil, fmt.Errorf("column_id is required for action=update_column")
			}
			params := map[string]any{"column_id": in.ColumnID}
			if strings.TrimSpace(in.Name) != "" {
				params["name"] = strings.TrimSpace(in.Name)
			}
			if strings.TrimSpace(in.Color) != "" {
				params["color"] = strings.TrimSpace(in.Color)
			}
			var out any
			if err := client.NewGetRequest("/api/project/column/update", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "delete_column":
			if in.ColumnID <= 0 {
				return nil, nil, fmt.Errorf("column_id is required for action=delete_column")
			}
			if err := client.DeleteColumn(in.ColumnID); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"deleted": true, "column_id": in.ColumnID})

		case "create_tag":
			if in.ProjectID <= 0 || strings.TrimSpace(in.Name) == "" {
				return nil, nil, fmt.Errorf("project_id and name are required for action=create_tag")
			}
			params := map[string]any{
				"project_id": in.ProjectID,
				"name":       strings.TrimSpace(in.Name),
			}
			if strings.TrimSpace(in.Color) != "" {
				params["color"] = strings.TrimSpace(in.Color)
			}
			var out any
			if err := client.NewGetRequest("/api/project/tag/save", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "update_tag":
			if in.ProjectID <= 0 || in.TagID <= 0 {
				return nil, nil, fmt.Errorf("project_id and tag_id are required for action=update_tag")
			}
			name := strings.TrimSpace(in.Name)
			color := strings.TrimSpace(in.Color)
			desc := strings.TrimSpace(in.Desc)
			if name == "" || color == "" {
				var tags []struct {
					ID    int    `json:"id"`
					Name  string `json:"name"`
					Color string `json:"color"`
					Desc  string `json:"desc"`
				}
				if err := client.NewGetRequest("/api/project/tag/list", map[string]any{"project_id": in.ProjectID}, &tags); err == nil {
					for _, t := range tags {
						if t.ID == in.TagID {
							if name == "" {
								name = t.Name
							}
							if color == "" {
								color = t.Color
							}
							if desc == "" {
								desc = t.Desc
							}
							break
						}
					}
				}
			}
			params := map[string]any{
				"id":         in.TagID,
				"project_id": in.ProjectID,
			}
			if name != "" {
				params["name"] = name
			}
			if color != "" {
				params["color"] = color
			}
			if desc != "" {
				params["desc"] = desc
			}
			var out any
			if err := client.NewGetRequest("/api/project/tag/save", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "delete_tag":
			if in.TagID <= 0 {
				return nil, nil, fmt.Errorf("tag_id is required for action=delete_tag")
			}
			if err := client.NewGetRequest("/api/project/tag/delete", map[string]any{"id": in.TagID}, nil); err != nil {
				return nil, nil, err
			}
			return jsonResult(map[string]any{"deleted": true, "tag_id": in.TagID})

		default:
			return nil, nil, fmt.Errorf("unsupported action %q", in.Action)
		}
	})
}
