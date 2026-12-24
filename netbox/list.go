package netbox

import "fmt"

// listAll returns every result from a paginated NetBox list call.
//
// fetch is called with increasing offsets, and returns one page of
// results plus NetBox's count of all matching objects.  listAll returns
// an error if it can't collect exactly that many, so callers never
// mistake a partial list for a complete one.
func listAll[T any](fetch func(offset int64) (page []T, count *int64, err error)) ([]T, error) {
	all := []T{}

	for {
		page, count, err := fetch(int64(len(all)))
		if err != nil {
			return nil, err
		}
		if count == nil {
			return nil, fmt.Errorf("NetBox response has no count")
		}
		all = append(all, page...)

		if len(page) == 0 || int64(len(all)) >= *count {
			if int64(len(all)) != *count {
				return nil, fmt.Errorf("got %d results from NetBox, want %d", len(all), *count)
			}
			return all, nil
		}
	}
}
