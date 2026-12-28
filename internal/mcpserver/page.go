package mcpserver

import (
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// pageInput is the paging of every list tool (CL-7).
type pageInput struct {
	Cursor string `json:"cursor,omitempty" jsonschema:"next_cursor of the previous page; omit for the first"`
	Limit  int    `json:"limit,omitempty" jsonschema:"items per page; 50 when omitted"`
}

func (p pageInput) request() app.PageRequest {
	return app.PageRequest{Cursor: p.Cursor, Limit: p.Limit}
}

// listed gives a page a list, never null, and says whether it was cut.
func listed[T any](page app.Page[T], err error, what string) (app.Page[T], string, error) {
	if err != nil {
		return app.Page[T]{}, "", err
	}
	if page.Items == nil {
		page.Items = []T{}
	}
	summary := fmt.Sprintf("%d of %d %s.", len(page.Items), page.Total, what)
	if page.NextCursor != "" {
		summary += " The list is cut: pass cursor " + page.NextCursor + " for more."
	}
	return page, summary, nil
}
