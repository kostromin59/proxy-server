package proxy_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"testing"
	"time"

	"proxy-server/internal/event"
	eventmock "proxy-server/internal/event/mocks"
	"proxy-server/internal/model"
	"proxy-server/internal/service/proxy"

	"go.uber.org/mock/gomock"
)

func TestRequest(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	edMock := eventmock.NewMockAsyncDispatcher(ctrl)
	proxyRegistryMock := NewMockProxyRegistry(ctrl)

	proxyService := proxy.NewService(edMock, proxyRegistryMock)

	t.Run("success without body", func(t *testing.T) {
		response := []byte("Hello, World!")
		login := "log"

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(response)
		}))
		defer ts.Close()

		tsURL, _ := url.Parse(ts.URL)
		host := tsURL.Hostname()
		port, _ := strconv.ParseUint(tsURL.Port(), 10, 16)

		proxy, err := model.NewProxy(
			string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "", "", host, uint16(port), time.Now().Add(24*time.Hour),
		)
		if err != nil {
			t.Fatalf("unable to create proxy: %q", err)
		}

		proxyRegistryMock.EXPECT().TakeNext(t.Context(), model.ProxyParams{}).Return(proxy, nil)
		edMock.EXPECT().AsyncDispatch(gomock.Any()).Do(func(arg any) {
			e, ok := arg.(event.Traffic)
			if !ok {
				t.Error("expected event to be of type event.Traffic")
			}

			expectedProxy := "http://" + host + fmt.Sprintf(":%d", port)
			if e.Proxy != expectedProxy {
				t.Errorf("expected proxy %q but got %q", expectedProxy, e.Proxy)
			}

			if e.ProxyType != string(proxy.Type) {
				t.Errorf("expected proxy type %q but got %q", proxy.Type, e.ProxyType)
			}

			if e.BytesCount != 226 {
				t.Errorf("expected bytes count %d but got %d", 226, e.BytesCount)
			}
		})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, nil)
		if err != nil {
			t.Fatalf("unable to build request: %q", err)
		}

		if _, err := proxyService.Request(t.Context(), login, model.ProxyParams{}, req); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("success without body with login and password", func(t *testing.T) {
		response := []byte("Hello, World!")
		login := "log"

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(response)
		}))
		defer ts.Close()

		tsURL, _ := url.Parse(ts.URL)
		host := tsURL.Hostname()
		port, _ := strconv.ParseUint(tsURL.Port(), 10, 16)

		proxy, err := model.NewProxy(
			string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", host, uint16(port), time.Now().Add(24*time.Hour),
		)
		if err != nil {
			t.Fatalf("unable to create proxy: %q", err)
		}

		proxyRegistryMock.EXPECT().TakeNext(t.Context(), model.ProxyParams{}).Return(proxy, nil)
		edMock.EXPECT().AsyncDispatch(gomock.Any()).Do(func(arg any) {
			e, ok := arg.(event.Traffic)
			if !ok {
				t.Error("expected event to be of type event.Traffic")
			}

			expectedProxy := "http://u:pass@" + host + fmt.Sprintf(":%d", port)
			if e.Proxy != expectedProxy {
				t.Errorf("expected proxy %q but got %q", expectedProxy, e.Proxy)
			}

			if e.ProxyType != string(proxy.Type) {
				t.Errorf("expected proxy type %q but got %q", proxy.Type, e.ProxyType)
			}

			if e.BytesCount != 226 {
				t.Errorf("expected bytes count %d but got %d", 226, e.BytesCount)
			}
		})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, nil)
		if err != nil {
			t.Fatalf("unable to build request: %q", err)
		}

		if _, err := proxyService.Request(t.Context(), login, model.ProxyParams{}, req); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("success with body", func(t *testing.T) {
		response := []byte("Hello, World!")
		body := []byte("Some body")
		login := "log"

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if !reflect.DeepEqual(b, body) {
				t.Errorf("expected body %q but got %q", body, b)
			}

			_, _ = w.Write(response)
		}))
		defer ts.Close()

		tsURL, _ := url.Parse(ts.URL)
		host := tsURL.Hostname()
		port, _ := strconv.ParseUint(tsURL.Port(), 10, 16)

		proxy, err := model.NewProxy(
			string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", host, uint16(port), time.Now().Add(24*time.Hour),
		)
		if err != nil {
			t.Fatalf("unable to create proxy: %q", err)
		}

		proxyRegistryMock.EXPECT().TakeNext(t.Context(), model.ProxyParams{}).Return(proxy, nil)
		edMock.EXPECT().AsyncDispatch(gomock.Any()).Do(func(arg any) {
			e, ok := arg.(event.Traffic)
			if !ok {
				t.Error("expected event to be of type event.Traffic")
			}

			expectedProxy := "http://u:pass@" + host + fmt.Sprintf(":%d", port)
			if e.Proxy != expectedProxy {
				t.Errorf("expected proxy %q but got %q", expectedProxy, e.Proxy)
			}

			if e.ProxyType != string(proxy.Type) {
				t.Errorf("expected proxy type %q but got %q", proxy.Type, e.ProxyType)
			}

			if e.BytesCount != 254 {
				t.Errorf("expected bytes count %d but got %d", 254, e.BytesCount)
			}
		})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, bytes.NewReader(body))
		if err != nil {
			t.Fatalf("unable to build request: %q", err)
		}

		if _, err := proxyService.Request(t.Context(), login, model.ProxyParams{}, req); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("success with headers", func(t *testing.T) {
		response := []byte("Hello, World!")
		login := "log"

		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(response)
		}))
		defer ts.Close()

		tsURL, _ := url.Parse(ts.URL)
		host := tsURL.Hostname()
		port, _ := strconv.ParseUint(tsURL.Port(), 10, 16)

		proxy, err := model.NewProxy(
			string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", host, uint16(port), time.Now().Add(24*time.Hour),
		)
		if err != nil {
			t.Fatalf("unable to create proxy: %q", err)
		}

		proxyRegistryMock.EXPECT().TakeNext(t.Context(), model.ProxyParams{}).Return(proxy, nil)
		edMock.EXPECT().AsyncDispatch(gomock.Any()).Do(func(arg any) {
			e, ok := arg.(event.Traffic)
			if !ok {
				t.Error("expected event to be of type event.Traffic")
			}

			expectedProxy := "http://u:pass@" + host + fmt.Sprintf(":%d", port)
			if e.Proxy != expectedProxy {
				t.Errorf("expected proxy %q but got %q", expectedProxy, e.Proxy)
			}

			if e.ProxyType != string(proxy.Type) {
				t.Errorf("expected proxy type %q but got %q", proxy.Type, e.ProxyType)
			}

			if e.BytesCount != 257 {
				t.Errorf("expected bytes count %d but got %d", 257, e.BytesCount)
			}
		})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, nil)
		if err != nil {
			t.Fatalf("unable to build request: %q", err)
		}

		req.Header.Add("my-test-header", "my test value")

		if _, err := proxyService.Request(t.Context(), login, model.ProxyParams{}, req); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("retry if status code equals or greater than 400", func(t *testing.T) {
		response := []byte("Hello, World!")
		login := "log"

		attempt := 1
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch attempt {
			case 1:
				w.WriteHeader(400)
				return
			case 2:
				w.WriteHeader(500)
				return
			}
			_, _ = w.Write(response)
		}))
		defer ts.Close()

		tsURL, _ := url.Parse(ts.URL)
		host := tsURL.Hostname()
		port, _ := strconv.ParseUint(tsURL.Port(), 10, 16)

		proxy, err := model.NewProxy(
			string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "", "", host, uint16(port), time.Now().Add(24*time.Hour),
		)
		if err != nil {
			t.Fatalf("unable to create proxy: %q", err)
		}

		proxyRegistryMock.EXPECT().TakeNext(t.Context(), model.ProxyParams{}).Times(3).Return(proxy, nil)
		edMock.EXPECT().AsyncDispatch(gomock.Any()).Times(3).Do(func(arg any) {
			e, ok := arg.(event.Traffic)
			if !ok {
				t.Error("expected event to be of type event.Traffic")
			}

			expectedProxy := "http://" + host + fmt.Sprintf(":%d", port)
			if e.Proxy != expectedProxy {
				t.Errorf("expected proxy %q but got %q", expectedProxy, e.Proxy)
			}

			if e.ProxyType != string(proxy.Type) {
				t.Errorf("expected proxy type %q but got %q", proxy.Type, e.ProxyType)
			}

			bytesCount := 226
			switch attempt {
			case 1, 2:
				bytesCount = 180
			}
			if e.BytesCount != int64(bytesCount) {
				t.Errorf("expected bytes count %d but got %d", bytesCount, e.BytesCount)
			}
		})

		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, nil)
		if err != nil {
			t.Fatalf("unable to build request: %q", err)
		}

		if _, err := proxyService.Request(t.Context(), login, model.ProxyParams{}, req); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})
}
