package proxymarket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "https://api.dashboard.proxy.market/"

type client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func newClient(apiKey, baseURL string) (*client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("api key is empty")
	}

	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return &client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}, nil
}

func (c *client) getResidentProxy(ctx context.Context) ([]proxy, error) {
	const op = "proxymarket.client.getResidentProxy"

	packages, err := c.getPackages(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	proxies := make([]proxy, 0)
	for _, p := range packages {
		if !p.IsActive {
			continue
		}

		req := getProxyListRequest{
			Type:      tarifTypeAll,
			ProxyType: proxyTypeResident,
			PackageID: p.ID,
		}

		encoded, err := json.Marshal(req)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		resp, err := c.request(ctx, http.MethodPost, "/dev-api/list/", bytes.NewReader(encoded), nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer resp.Body.Close()

		var response getProxyListResponse
		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		if response.List.Error {
			return nil, fmt.Errorf("%s: response list error", op)
		}

		proxies = append(proxies, response.List.Data...)
	}

	return proxies, nil
}

func (c *client) getPackages(ctx context.Context) ([]proxyPackage, error) {
	const op = "proxymarket.client.getPackages"

	packages := make([]proxyPackage, 0)

	page := int64(1)
	for {
		var (
			response proxyPackageResponse
			pageErr  error
		)

		func() {
			resp, err := c.request(
				ctx,
				http.MethodGet,
				"/dev-api/v2/packages/",
				nil,
				map[string]string{
					"perPage": "50",
					"page":    fmt.Sprintf("%d", page),
				})
			if err != nil {
				pageErr = err
				return
			}
			defer resp.Body.Close()

			if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
				pageErr = err
				return
			}
		}()

		if pageErr != nil {
			return nil, fmt.Errorf("%s: %w (page %d)", op, pageErr, page)
		}

		packages = append(packages, response.Data...)

		if page == response.Metadata.LastPage {
			break
		}

		page++
	}

	return packages, nil
}

func (c *client) getServerProxy(ctx context.Context) ([]proxy, error) {
	const op = "proxymarket.client.getServerProxy"

	resp, err := c.request(ctx, http.MethodPost, "/dev-api/list/", nil, map[string]string{
		"type":       "all",
		"proxy_type": "server",
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	var response getProxyListResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return response.List.Data, nil
}

func (c *client) request(ctx context.Context, method, path string, body io.Reader, params map[string]string) (*http.Response, error) {
	const op = "proxymarket.client.request"

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(params) != 0 {
		q := u.Query()
		for k, v := range params {
			q.Add(k, v)
		}
		u.RawQuery = q.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, u.JoinPath(path, c.apiKey).String(), body)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return resp, nil
}
