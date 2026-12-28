package core

import (
	"strconv"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// The page sizes of lists (CL-7).
const (
	defaultLimit = 50
	maxLimit     = 500
)

// window returns the offset and size a page request asks for.
func window(req app.PageRequest) (offset, limit int, err error) {
	if req.Cursor != "" {
		offset, err = strconv.Atoi(req.Cursor)
		if err != nil || offset < 0 {
			return 0, 0, invalid("the cursor is not valid", "use the next_cursor of the previous page, or none")
		}
	}
	limit = req.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	return offset, min(limit, maxLimit), nil
}

// page wraps the items found at offset among total.
func page[T any](items []T, offset, total int) app.Page[T] {
	out := app.Page[T]{Items: items, Total: total}
	if next := offset + len(items); len(items) > 0 && next < total {
		out.NextCursor = strconv.Itoa(next)
	}
	return out
}

// paginate cuts one page out of a whole list.
func paginate[T any](all []T, req app.PageRequest) (app.Page[T], error) {
	offset, limit, err := window(req)
	if err != nil {
		return app.Page[T]{}, err
	}
	from := min(offset, len(all))
	return page(all[from:min(from+limit, len(all))], from, len(all)), nil
}
