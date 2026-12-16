package palrest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	contractGameVersion = "v1.1.0"
	contractPrefix      = "/v1/api"
	contractUser        = "admin"
	contractPassword    = "contract-password"
)

type contractEndpoint struct {
	name          string
	method        string
	path          string
	requestBody   string
	responseBody  string
	errorStatuses []int
	invoke        func(*Client) (any, error)
}

func TestRESTContract_Success(t *testing.T) {
	for _, endpoint := range contractEndpoints(t) {
		t.Run(endpoint.name, func(t *testing.T) {
			server := newContractServer(t, endpoint, http.StatusOK)
			defer server.Close()

			client, err := NewClient(server.URL, contractPassword)
			if err != nil {
				t.Fatalf("NewClient failed: %v", err)
			}
			result, err := endpoint.invoke(client)
			if err != nil {
				t.Fatalf("endpoint failed: %v", err)
			}
			if endpoint.method == http.MethodGet {
				want := reflect.New(reflect.TypeOf(result).Elem()).Interface()
				decodeContractFixture(t, endpoint.responseBody, want)
				if !reflect.DeepEqual(result, want) {
					t.Fatalf("response mismatch for %s:\ngot:  %+v\nwant: %+v", endpoint.name, result, want)
				}
			}
		})
	}
}

func TestRESTContract_ErrorStatuses(t *testing.T) {
	for _, endpoint := range contractEndpoints(t) {
		for _, status := range endpoint.errorStatuses {
			status := status
			t.Run(fmt.Sprintf("%s/%d", endpoint.name, status), func(t *testing.T) {
				assertContractError(t, endpoint, status)
			})
		}
	}
}

func assertContractError(t *testing.T, endpoint contractEndpoint, status int) {
	t.Helper()

	server := newContractServer(t, endpoint, status)
	defer server.Close()

	client, err := NewClient(server.URL, contractPassword)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	_, err = endpoint.invoke(client)
	if err == nil {
		t.Fatalf("expected status %d error", status)
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != status {
		t.Fatalf("unexpected status: got %d, want %d", apiErr.StatusCode, status)
	}
	if apiErr.Method != endpoint.method {
		t.Errorf("unexpected method: got %q, want %q", apiErr.Method, endpoint.method)
	}
	if apiErr.Path != endpoint.path {
		t.Errorf("unexpected path: got %q, want %q", apiErr.Path, endpoint.path)
	}
	if apiErr.ResponseBody == "" {
		t.Error("expected an error response body")
	}
}

func contractEndpoints(t *testing.T) []contractEndpoint {
	t.Helper()

	return []contractEndpoint{
		{
			name:          "info",
			method:        http.MethodGet,
			path:          "/info",
			responseBody:  readContractFixture(t, "info.json"),
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return client.GetServerInfo(context.Background())
			},
		},
		{
			name:          "players",
			method:        http.MethodGet,
			path:          "/players",
			responseBody:  readContractFixture(t, "players.json"),
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return client.GetPlayerList(context.Background())
			},
		},
		{
			name:          "settings",
			method:        http.MethodGet,
			path:          "/settings",
			responseBody:  readContractFixture(t, "settings.json"),
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return client.GetServerSettings(context.Background())
			},
		},
		{
			name:          "metrics",
			method:        http.MethodGet,
			path:          "/metrics",
			responseBody:  readContractFixture(t, "metrics.json"),
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return client.GetServerMetrics(context.Background())
			},
		},
		{
			name:          "game-data",
			method:        http.MethodGet,
			path:          "/game-data",
			responseBody:  readContractFixture(t, "game-data.json"),
			errorStatuses: []int{http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return client.GetGameData(context.Background())
			},
		},
		{
			name:          "announce",
			method:        http.MethodPost,
			path:          "/announce",
			requestBody:   `{"message":"Server maintenance"}`,
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.MakeAnnouncement(context.Background(), "Server maintenance")
			},
		},
		{
			name:          "kick",
			method:        http.MethodPost,
			path:          "/kick",
			requestBody:   `{"userid":"steam_123","message":"Please reconnect"}`,
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.KickPlayer(context.Background(), "steam_123", "Please reconnect")
			},
		},
		{
			name:          "ban",
			method:        http.MethodPost,
			path:          "/ban",
			requestBody:   `{"userid":"steam_123","message":"Rule violation"}`,
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.BanPlayer(context.Background(), "steam_123", "Rule violation")
			},
		},
		{
			name:          "unban",
			method:        http.MethodPost,
			path:          "/unban",
			requestBody:   `{"userid":"steam_123"}`,
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.UnbanPlayer(context.Background(), "steam_123")
			},
		},
		{
			name:          "save",
			method:        http.MethodPost,
			path:          "/save",
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.SaveServerState(context.Background())
			},
		},
		{
			name:          "shutdown",
			method:        http.MethodPost,
			path:          "/shutdown",
			requestBody:   `{"waittime":30,"message":"Scheduled maintenance"}`,
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.ShutdownServer(context.Background(), 30, "Scheduled maintenance")
			},
		},
		{
			name:          "stop",
			method:        http.MethodPost,
			path:          "/stop",
			errorStatuses: []int{http.StatusBadRequest, http.StatusUnauthorized},
			invoke: func(client *Client) (any, error) {
				return nil, client.StopServer(context.Background())
			},
		},
	}
}

func newContractServer(t *testing.T, endpoint contractEndpoint, status int) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertContractRequestMetadata(t, endpoint, r)
		assertContractRequestBody(t, endpoint, r)
		writeContractResponse(w, endpoint, status)
	}))
}

func assertContractRequestMetadata(t *testing.T, endpoint contractEndpoint, r *http.Request) {
	t.Helper()

	if r.Method != endpoint.method {
		t.Errorf("%s: method = %s, want %s", endpoint.name, r.Method, endpoint.method)
	}
	if r.URL.Path != contractPrefix+endpoint.path {
		t.Errorf("%s: path = %s, want %s", endpoint.name, r.URL.Path, contractPrefix+endpoint.path)
	}
	if r.URL.RawQuery != "" {
		t.Errorf("%s: unexpected query string: %q", endpoint.name, r.URL.RawQuery)
	}
	username, password, ok := r.BasicAuth()
	if !ok || username != contractUser || password != contractPassword {
		t.Errorf("%s: unexpected basic auth: username=%q authenticated=%t", endpoint.name, username, ok)
	}
	wantAccept := "application/json"
	if endpoint.method == http.MethodPost {
		wantAccept = "text/plain"
	}
	if got := r.Header.Get("Accept"); got != wantAccept {
		t.Errorf("%s: Accept = %q, want %s", endpoint.name, got, wantAccept)
	}
	if got := r.Header.Get("User-Agent"); got != "palrest-go" {
		t.Errorf("%s: User-Agent = %q, want palrest-go", endpoint.name, got)
	}
}

func assertContractRequestBody(t *testing.T, endpoint contractEndpoint, r *http.Request) {
	t.Helper()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Errorf("%s: reading request body: %v", endpoint.name, err)
		return
	}
	if endpoint.requestBody == "" {
		if len(body) != 0 {
			t.Errorf("%s: unexpected request body: %s", endpoint.name, body)
		}
		if got := r.Header.Get("Content-Type"); got != "" {
			t.Errorf("%s: unexpected Content-Type for empty body: %q", endpoint.name, got)
		}
		return
	}
	if got := r.Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("%s: Content-Type = %q, want application/json", endpoint.name, got)
	}
	assertContractJSON(t, endpoint.name+" request", body, []byte(endpoint.requestBody))
}

func writeContractResponse(w http.ResponseWriter, endpoint contractEndpoint, status int) {
	if status != http.StatusOK {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"error":"request failed"}`)
		return
	}
	if endpoint.method == http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, endpoint.responseBody)
}

func decodeContractFixture(t *testing.T, raw string, out any) {
	t.Helper()

	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		t.Fatalf("decode contract fixture: %v", err)
	}
}

func assertContractJSON(t *testing.T, name string, got, want []byte) {
	t.Helper()

	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Errorf("%s: invalid JSON: %v", name, err)
		return
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Errorf("%s: invalid expected JSON: %v", name, err)
		return
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("%s: got %s, want %s", name, got, want)
	}
}

func readContractFixture(t *testing.T, name string) string {
	t.Helper()

	path := filepath.Join("testdata", "contract", contractGameVersion, name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read contract fixture %s: %v", path, err)
	}
	return strings.TrimSpace(string(data))
}
