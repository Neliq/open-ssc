package catalog

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// MaxPhotoBytes caps a product photo, for uploads and downloads alike.
const MaxPhotoBytes = 5 << 20

// Client reads the catalog from a dashboard.
type Client struct {
	base string
	hc   *http.Client
}

// NewClient talks to the dashboard at baseURL (e.g. http://192.168.1.20:7420).
// hc must not have an overall timeout, since Watch holds a long-lived stream;
// use contexts for deadlines.
func NewClient(baseURL string, hc *http.Client) *Client {
	if hc == nil {
		hc = http.DefaultClient
	}
	return &Client{base: strings.TrimRight(baseURL, "/"), hc: hc}
}

// BaseURL is the dashboard address this client talks to.
func (c *Client) BaseURL() string { return c.base }

func (c *Client) get(ctx context.Context, path string, header http.Header) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	return c.hc.Do(req)
}

// Fetch downloads the catalog. Pass the ETag of the copy you have to get
// notModified instead of a body when nothing changed.
func (c *Client) Fetch(ctx context.Context, etag string) (cat Catalog, newETag string, notModified bool, err error) {
	h := http.Header{}
	if etag != "" {
		h.Set("If-None-Match", etag)
	}
	resp, err := c.get(ctx, CatalogPath, h)
	if err != nil {
		return Catalog{}, "", false, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotModified:
		return Catalog{}, etag, true, nil
	case http.StatusOK:
	default:
		return Catalog{}, "", false, fmt.Errorf("catalog: dashboard answered %s", resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&cat); err != nil {
		return Catalog{}, "", false, fmt.Errorf("catalog: reading catalog: %w", err)
	}
	return cat, resp.Header.Get("ETag"), false, nil
}

// FetchPhoto downloads a product photo by its Image path.
func (c *Client) FetchPhoto(ctx context.Context, image string) ([]byte, error) {
	if !strings.HasPrefix(image, MediaPrefix) {
		return nil, fmt.Errorf("catalog: unexpected photo path %q", image)
	}
	resp, err := c.get(ctx, image, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog: photo %s: %s", image, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxPhotoBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxPhotoBytes {
		return nil, fmt.Errorf("catalog: photo %s is too large", image)
	}
	return data, nil
}

// Watch subscribes to catalog changes. The channel receives the new version
// after each change and closes when the stream ends or ctx is cancelled.
func (c *Client) Watch(ctx context.Context) (<-chan int64, error) {
	resp, err := c.get(ctx, EventsPath, http.Header{"Accept": {"text/event-stream"}})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("catalog: events: %s", resp.Status)
	}
	ch := make(chan int64)
	go func() {
		defer close(ch)
		defer resp.Body.Close()
		sc := bufio.NewScanner(resp.Body)
		var event, data string
		for sc.Scan() {
			line := sc.Text()
			switch {
			case line == "":
				if event == "version" {
					if v, err := strconv.ParseInt(data, 10, 64); err == nil {
						select {
						case ch <- v:
						case <-ctx.Done():
							return
						}
					}
				}
				event, data = "", ""
			case strings.HasPrefix(line, ":"):
				// comment / keep-alive
			case strings.HasPrefix(line, "event:"):
				event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			}
		}
	}()
	return ch, nil
}
