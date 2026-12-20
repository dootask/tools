package mcpserver

import (
	"context"
	"fmt"
	"strings"
	"sync"

	dootask "github.com/dootask/tools/server/go"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var allSearchTypes = []string{"task", "project", "file", "contact", "message"}

type searchInput struct {
	Query string   `json:"query" jsonschema:"Search keyword"`
	Types []string `json:"types,omitempty" jsonschema:"Optional scope list: task, project, file, contact, message (default: all)"`
	Take  int      `json:"take,omitempty" jsonschema:"Max results per category (default 5)"`
}

type getUserInput struct {
	Action  string `json:"action" jsonschema:"Operation: me (current user & departments), search (by keyword), basic (batch lookup by user_ids)"`
	Keyword string `json:"keyword,omitempty" jsonschema:"Search keyword (for action=search)"`
	UserIDs []int  `json:"user_ids,omitempty" jsonschema:"User ID list, 1-50 items (for action=basic)"`
}

func registerSearchAndUserTools(s *mcp.Server, client *dootask.Client) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "search",
		Description: "Unified search across tasks, projects, files, contacts, and messages.",
		Annotations: readOnlyAnnotations("Unified Search"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in searchInput) (*mcp.CallToolResult, any, error) {
		q := strings.TrimSpace(in.Query)
		if q == "" {
			return nil, nil, fmt.Errorf("query is required")
		}
		selected := in.Types
		if len(selected) == 0 {
			selected = allSearchTypes
		}
		take := in.Take
		if take <= 0 {
			take = 5
		}

		results := make(map[string]any, len(selected))
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, t := range selected {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			wg.Add(1)
			go func(typ string) {
				defer wg.Done()
				var out any
				err := client.NewGetRequest("/api/search/"+typ, map[string]any{
					"key":  q,
					"take": take,
				}, &out)
				mu.Lock()
				if err != nil {
					results[typ] = map[string]any{"error": err.Error()}
				} else {
					results[typ] = out
				}
				mu.Unlock()
			}(t)
		}
		wg.Wait()
		return jsonResult(results)
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_user",
		Description: "Query user info: action=me (current user profile & departments), action=search (search users by keyword), action=basic (batch fetch basic info for 1-50 user_ids).",
		Annotations: readOnlyAnnotations("Query Users"),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in getUserInput) (*mcp.CallToolResult, any, error) {
		switch in.Action {
		case "me":
			info, err := client.GetUserInfo(true)
			if err != nil {
				return nil, nil, err
			}
			depts, _ := client.GetUserDepartments()
			return jsonResult(map[string]any{
				"user":        info,
				"departments": depts,
			})

		case "search":
			kw := strings.TrimSpace(in.Keyword)
			if kw == "" {
				return nil, nil, fmt.Errorf("keyword is required for action=search")
			}
			var out any
			if err := client.NewGetRequest("/api/users/search", map[string]any{"keys[key]": kw}, &out); err != nil {
				return nil, nil, err
			}
			return jsonResult(out)

		case "basic":
			if len(in.UserIDs) == 0 || len(in.UserIDs) > 50 {
				return nil, nil, fmt.Errorf("user_ids must contain 1-50 IDs for action=basic")
			}
			users, err := client.GetUsersBasic(in.UserIDs)
			if err != nil {
				return nil, nil, err
			}
			return jsonResult(users)

		default:
			return nil, nil, fmt.Errorf("unsupported action %q (use: me, search, basic)", in.Action)
		}
	})
}
