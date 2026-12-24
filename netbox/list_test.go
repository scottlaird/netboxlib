package netbox

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	httptransport "github.com/go-openapi/runtime/client"
	"github.com/netbox-community/go-netbox/v3/netbox/client"
)

const testPageSize = 3

// newTestClient returns a client for a fake NetBox that holds total
// objects of every type, returns at most testPageSize of them per
// request, and claims to have count.
func newTestClient(t *testing.T, total, count int) *client.NetBoxAPI {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			http.Error(w, "bad offset", http.StatusBadRequest)
			return
		}

		results := []map[string]any{}
		for i := offset; i < total && len(results) < testPageSize; i++ {
			obj := map[string]any{"id": i + 1}
			switch {
			case strings.HasSuffix(r.URL.Path, "/devices/"):
				obj["name"] = fmt.Sprintf("sw%d", i)
			case strings.HasSuffix(r.URL.Path, "/interfaces/"):
				obj["name"] = fmt.Sprintf("eth%d", i)
				obj["device"] = map[string]any{"id": 1, "name": "sw1"}
				obj["type"] = map[string]any{"value": "virtual", "label": "Virtual"}
			case strings.HasSuffix(r.URL.Path, "/ip-addresses/"):
				obj["address"] = fmt.Sprintf("10.0.0.%d/32", i+1)
			case strings.HasSuffix(r.URL.Path, "/prefixes/"):
				obj["prefix"] = fmt.Sprintf("10.0.%d.0/24", i+1)
			case strings.HasSuffix(r.URL.Path, "/ip-ranges/"):
				obj["start_address"] = fmt.Sprintf("10.0.%d.1/24", i+1)
				obj["end_address"] = fmt.Sprintf("10.0.%d.9/24", i+1)
			}
			results = append(results, obj)
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"count": count, "results": results}); err != nil {
			t.Errorf("Encode() returned error: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	host := strings.TrimPrefix(srv.URL, "http://")
	return client.New(httptransport.New(host, client.DefaultBasePath, []string{"http"}), nil)
}

// lists calls each List function and returns the IDs it found.
var lists = map[string]func(*client.NetBoxAPI) ([]int64, error){
	"ListIPAddrs": func(c *client.NetBoxAPI) (ids []int64, err error) {
		l, err := ListIPAddrs(c)
		for _, x := range l {
			ids = append(ids, x.ID)
		}
		return ids, err
	},
	"ListIPPrefixes": func(c *client.NetBoxAPI) (ids []int64, err error) {
		l, err := ListIPPrefixes(c)
		for _, x := range l {
			ids = append(ids, x.ID)
		}
		return ids, err
	},
	"ListIPRanges": func(c *client.NetBoxAPI) (ids []int64, err error) {
		l, err := ListIPRanges(c)
		for _, x := range l {
			ids = append(ids, x.ID)
		}
		return ids, err
	},
	"ListDevices": func(c *client.NetBoxAPI) (ids []int64, err error) {
		l, err := ListDevices(c)
		for _, x := range l {
			ids = append(ids, x.ID)
		}
		return ids, err
	},
	"ListInterfaces": func(c *client.NetBoxAPI) (ids []int64, err error) {
		l, err := ListInterfaces(c)
		for _, x := range l {
			ids = append(ids, x.ID)
		}
		return ids, err
	},
}

func TestListReadsEveryPage(t *testing.T) {
	for name, list := range lists {
		for _, total := range []int{0, 1, testPageSize, testPageSize + 1, 2 * testPageSize, 2*testPageSize + 1} {
			t.Run(fmt.Sprintf("%s/%d", name, total), func(t *testing.T) {
				got, err := list(newTestClient(t, total, total))
				if err != nil {
					t.Fatalf("%s() returned error: %v", name, err)
				}
				if len(got) != total {
					t.Fatalf("%s() returned %d results, want %d", name, len(got), total)
				}
				for i, id := range got {
					if want := int64(i + 1); id != want {
						t.Errorf("%s() result %d has ID %d, want %d", name, i, id, want)
					}
				}
			})
		}
	}
}

func TestListRejectsPartialResults(t *testing.T) {
	for name, list := range lists {
		t.Run(name, func(t *testing.T) {
			got, err := list(newTestClient(t, 4, 5))
			if err == nil {
				t.Errorf("%s() = %v, want an error", name, got)
			}
		})
	}
}
