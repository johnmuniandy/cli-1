package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRESTPaginate(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if r.URL.Path == "/items" && r.URL.Query().Get("page") == "" {
			w.Header().Set("Link", `<http://`+r.Host+`/items?page=2>; rel="next"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"id": 1}, {"id": 2}, {"id": 3}]`))
		} else if r.URL.Path == "/items" && r.URL.Query().Get("page") == "2" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"id": 4}, {"id": 5}]`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewClient(server.Client())

	var allItems []map[string]interface{}
	err := client.RESTPaginate(server.URL+"/items", 10, func(resp *http.Response) (int, error) {
		var items []map[string]interface{}
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return 0, err
		}
		if err := json.Unmarshal(body, &items); err != nil {
			return 0, err
		}
		allItems = append(allItems, items...)
		return len(items), nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 requests, got %d", requestCount)
	}

	if len(allItems) != 5 {
		t.Errorf("expected 5 items, got %d", len(allItems))
	}
}

func TestGraphQLPaginate(t *testing.T) {
	client := NewClient(nil)

	pages := []struct {
		hasNextPage bool
		endCursor   string
		itemsCount  int
	}{
		{hasNextPage: true, endCursor: "cursor1", itemsCount: 3},
		{hasNextPage: false, endCursor: "", itemsCount: 2},
	}

	callCount := 0
	var totalItems int
	err := client.GraphQLPaginate(10, func(endCursor string) (bool, string, int, error) {
		if callCount == 0 && endCursor != "" {
			t.Errorf("expected empty endCursor on first call, got %q", endCursor)
		}
		if callCount == 1 && endCursor != "cursor1" {
			t.Errorf("expected endCursor 'cursor1' on second call, got %q", endCursor)
		}

		page := pages[callCount]
		callCount++
		totalItems += page.itemsCount
		return page.hasNextPage, page.endCursor, page.itemsCount, nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if callCount != 2 {
		t.Errorf("expected 2 calls, got %d", callCount)
	}

	if totalItems != 5 {
		t.Errorf("expected 5 items, got %d", totalItems)
	}
}
