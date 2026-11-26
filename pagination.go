package billstrato

import (
	"context"
	"iter"
	"net/url"
	"strconv"
)

// Page selects a slice of a long list. Limit is 1 to 200 (default 50).
type Page struct {
	Limit  int32
	Offset int32
}

func (p Page) query(q url.Values) url.Values {
	if q == nil {
		q = url.Values{}
	}
	limit := p.Limit
	if limit <= 0 {
		limit = 50
	}
	q.Set("max_entries", strconv.Itoa(int(min(limit, 200))))
	q.Set("entry_offset", strconv.Itoa(int(max(p.Offset, 0))))
	return q
}

// all walks every page of a list.
//
//	for c, err := range client.Customers.All(ctx, billstrato.CustomerListParams{}) {
//		if err != nil { return err }
//		fmt.Println(c.AppUserID)
//	}
func all[T any](ctx context.Context, pageSize int32, fetch func(context.Context, Page) ([]T, error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		size := pageSize
		if size <= 0 || size > 200 {
			size = 100
		}
		var offset int32
		for {
			items, err := fetch(ctx, Page{Limit: size, Offset: offset})
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, it := range items {
				if !yield(it, nil) {
					return
				}
			}
			if int32(len(items)) < size {
				return
			}
			offset += size
		}
	}
}

func setOpt(q url.Values, name, value string) {
	if value != "" {
		q.Set(name, value)
	}
}
