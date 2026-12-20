package mcpserver

import (
	"context"
	"fmt"
	"strings"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type queryFileInput struct {
	Action      string `json:"action" jsonschema:"Operation: list, search, get, fetch, outline, read"`
	PID         int    `json:"pid,omitempty" jsonschema:"Parent folder ID (for action=list; 0 for root)"`
	Keyword     string `json:"keyword,omitempty" jsonschema:"Search keyword, file ID, or share link (for action=search)"`
	Take        int    `json:"take,omitempty" jsonschema:"Max results (for action=search)"`
	FileID      string `json:"file_id,omitempty" jsonschema:"File ID (for action=get, outline, read)"`
	WithContent bool   `json:"with_content,omitempty" jsonschema:"Include text content (for action=get)"`
	Path        string `json:"path,omitempty" jsonschema:"File path (for action=fetch)"`
	Offset      int    `json:"offset,omitempty" jsonschema:"Start offset (for action=fetch or read)"`
	Limit       int    `json:"limit,omitempty" jsonschema:"Max length/lines (for action=fetch or read)"`
}

func registerFileTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "query_file",
		Description: "Read-only file queries: action=list (browse folder), action=search (by keyword/ID/share link), action=get (file details & optional text), action=fetch (read text by path), action=outline (document structure), action=read (paged document content).",
		Annotations: readOnlyAnnotations("Query Files"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in queryFileInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "list":
			params := map[string]any{}
			if in.PID > 0 {
				params["pid"] = in.PID
			}
			var out any
			if err := client.NewGetRequest("/api/file/lists", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "search":
			kw := strings.TrimSpace(in.Keyword)
			if kw == "" {
				return nil, nil, fmt.Errorf("keyword is required for action=search")
			}
			params := map[string]any{"key": kw}
			if in.Take > 0 {
				params["take"] = in.Take
			}
			var out any
			if err := client.NewGetRequest("/api/file/search", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "get":
			if strings.TrimSpace(in.FileID) == "" {
				return nil, nil, fmt.Errorf("file_id is required for action=get")
			}
			params := map[string]any{"id": strings.TrimSpace(in.FileID)}
			if in.WithContent {
				params["with_text"] = "yes"
			}
			var out any
			if err := client.NewGetRequest("/api/file/one", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "fetch":
			if strings.TrimSpace(in.Path) == "" {
				return nil, nil, fmt.Errorf("path is required for action=fetch")
			}
			params := map[string]any{"path": strings.TrimSpace(in.Path)}
			if in.Offset > 0 {
				params["offset"] = in.Offset
			}
			if in.Limit > 0 {
				params["limit"] = in.Limit
			}
			var out any
			if err := client.NewGetRequest("/api/file/fetch", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "outline":
			if strings.TrimSpace(in.FileID) == "" {
				return nil, nil, fmt.Errorf("file_id is required for action=outline")
			}
			var out any
			if err := client.NewGetRequest("/api/file/ai/outline", map[string]any{"id": strings.TrimSpace(in.FileID)}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "read":
			if strings.TrimSpace(in.FileID) == "" {
				return nil, nil, fmt.Errorf("file_id is required for action=read")
			}
			params := map[string]any{"id": strings.TrimSpace(in.FileID)}
			if in.Offset > 0 {
				params["offset"] = in.Offset
			}
			if in.Limit > 0 {
				params["limit"] = in.Limit
			}
			var out any
			if err := client.NewGetRequest("/api/file/ai/read", params, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: list, search, get, fetch, outline, read)", in.Action)
		}
	})
}
