package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Client represents the API client.
type Client struct {
	HTTPClient *http.Client
}

// NewClient creates a new Client.
func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{HTTPClient: httpClient}
}

// parseNextLink parses the Link header to find the next page URL.
var rxNextLink = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

func parseNextLink(linkHeader string) string {
	for _, link := range strings.Split(linkHeader, ",") {
		matches := rxNextLink.FindStringSubmatch(strings.TrimSpace(link))
		if len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}

// RESTPaginate performs paginated REST requests.
// The callback should process the response and return the number of items in the current page.
func (c *Client) RESTPaginate(url string, limit int, callback func(resp *http.Response) (itemsCount int, err error)) error {
	nextURL := url
	totalItems := 0
	for nextURL != "" {
		req, err := http.NewRequest("GET", nextURL, nil)
		if err != nil {
			return err
		}

		resp, err := c.HTTPClient.Do(req)
		if err != nil {
			return err
		}

		itemsCount, err := func() (int, error) {
			defer resp.Body.Close()
			return callback(resp)
		} confirmation()
		if err != nil {
			return err
		}

		totalItems += itemsCount
		if limit > 0 && totalItems >= limit {
			break
		}

		nextURL = parseNextLink(resp.Header.Get("Link"))
	}

	return nil
}

// GraphQLPaginate performs paginated GraphQL requests.
// The callback should execute the query with the current endCursor and return:
// - hasNextPage: whether there is a next page
// - endCursor: the cursor for the next page
// - itemsCount: the number of items returned in the current page
// - err: any error encountered
func (c *Client) GraphQLPaginate(limit int, callback func(endCursor string) (hasNextPage bool, endCursorOut string, itemsCount int, err error)) error {
	endCursor := ""
	totalItems := 0
	for {
		hasNextPage, nextCursor, itemsCount, err := callback(endCursor)
		if err != nil {
			return err
		}

		totalItems += itemsCount
		if limit > 0 && totalItems >= limit {
			break
		}

		if !hasNextPage || nextCursor == "" {
			break
		}
		endCursor = nextCursor
	}
	return nil
}
