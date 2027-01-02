package botdocs

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func Download(ctx context.Context, client *http.Client, source string) ([]byte, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if source == "" {
		source = SourceURL
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	origin := request.URL
	if (origin.Scheme != "https" && origin.Scheme != "http") || origin.Hostname() == "" || origin.User != nil {
		return nil, fmt.Errorf("%w: invalid documentation origin", ErrRejected)
	}
	request.Header.Set("User-Agent", "GTG-botapi-catalog/1.0")
	sender := client
	canonical, _ := url.Parse(SourceURL)
	if sameOrigin(canonical, origin) {
		local := *client
		local.CheckRedirect = func(next *http.Request, via []*http.Request) error {
			if len(via) >= 10 || !sameOrigin(origin, next.URL) {
				return fmt.Errorf("%w: unsupported documentation redirect", ErrRejected)
			}
			if client.CheckRedirect != nil {
				return client.CheckRedirect(next, via)
			}
			return nil
		}
		sender = &local
	}
	response, err := sender.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("botdocs: unexpected HTTP status %d", response.StatusCode)
	}
	return ReadSource(response.Body)
}

func sameOrigin(a, b *url.URL) bool {
	port := func(u *url.URL) string {
		if p := u.Port(); p != "" {
			return p
		}
		if u.Scheme == "https" {
			return "443"
		}
		return "80"
	}
	return a != nil && b != nil && b.User == nil && a.Scheme == b.Scheme &&
		strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
}
