package whatsapp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewRequiresURLAndKey(t *testing.T) {
	if _, err := New("", "key"); err == nil {
		t.Fatal("expected error for missing base URL")
	}
	if _, err := New("http://localhost:8081", ""); err == nil {
		t.Fatal("expected error for missing API key")
	}
}

func TestCreateInstanceAndGetQR_Success(t *testing.T) {
	const wantQR = "data:image/png;base64,qr123"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertCreateRequest(t, r)

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"instance": map[string]any{
				"instanceName": "instance_tenant_abc",
				"status":       "created",
			},
			"hash": "token",
			"qrcode": map[string]any{
				"code":   "2@abc",
				"base64": wantQR,
			},
		})
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	qr, err := client.CreateInstanceAndGetQR(context.Background(), "instance_tenant_abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if qr != wantQR {
		t.Fatalf("qr = %q, want %q", qr, wantQR)
	}
}

func TestCreateInstanceAndGetQR_AlreadyExistsFallsBackToConnect(t *testing.T) {
	const wantQR = "data:image/png;base64,retryQR"
	connectCalled := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/instance/create" {
			assertCreateRequest(t, r)
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "Instance already exists"})
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/instance/connect/instance_tenant_abc" {
			connectCalled = true
			if got := r.Header.Get("apikey"); got != "global-key" {
				t.Fatalf("connect apikey header = %q, want %q", got, "global-key")
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"qrcode": map[string]any{"base64": wantQR},
			})
			return
		}
		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	qr, err := client.CreateInstanceAndGetQR(context.Background(), "instance_tenant_abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if qr != wantQR {
		t.Fatalf("qr = %q, want %q", qr, wantQR)
	}
	if !connectCalled {
		t.Fatal("expected connect endpoint to be called")
	}
}

func TestCreateInstanceAndGetQR_EmptyQRFallsBackToConnect(t *testing.T) {
	const wantQR = "data:image/png;base64,lateQR"
	connectCalled := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/instance/create" {
			assertCreateRequest(t, r)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"instance": map[string]any{"instanceName": "instance_tenant_abc", "status": "created"},
				"qrcode":   map[string]any{},
			})
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/instance/connect/instance_tenant_abc" {
			connectCalled = true
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]any{"qrcode": wantQR})
			return
		}
		t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	qr, err := client.CreateInstanceAndGetQR(context.Background(), "instance_tenant_abc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if qr != wantQR {
		t.Fatalf("qr = %q, want %q", qr, wantQR)
	}
	if !connectCalled {
		t.Fatal("expected connect endpoint to be called")
	}
}

func TestCreateInstanceAndGetQR_CreateServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "boom"})
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	_, err = client.CreateInstanceAndGetQR(context.Background(), "instance_tenant_abc")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "create instance failed") {
		t.Fatalf("error = %v, want create instance failure", err)
	}
}

func TestCreateInstanceAndGetQR_ConnectServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/instance/create" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"qrcode": ""})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	_, err = client.CreateInstanceAndGetQR(context.Background(), "instance_tenant_abc")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "connect instance failed") {
		t.Fatalf("error = %v, want connect instance failure", err)
	}
}

func TestCreateInstanceAndGetQR_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"qrcode": map[string]any{"base64": "data:image/png;base64,qr"}})
	}))
	defer server.Close()

	client, err := NewWithHTTPClient(server.URL, "global-key", &http.Client{Timeout: 10 * time.Millisecond})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	ctx := context.Background()
	_, err = client.CreateInstanceAndGetQR(ctx, "instance_tenant_abc")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("error = %v, want deadline exceeded", err)
	}
}

func TestSendTextMessage_Success(t *testing.T) {
	var got sendTextRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %q, want POST", r.Method)
		}
		if r.URL.Path != "/message/sendText/instance_tenant_abc" {
			t.Fatalf("path = %q, want /message/sendText/instance_tenant_abc", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want application/json", got)
		}
		if got := r.Header.Get("apikey"); got != "global-key" {
			t.Fatalf("apikey header = %q, want global-key", got)
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}

		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	if err := client.SendTextMessage(context.Background(), "instance_tenant_abc", "5511999999999", "Hello"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got.Number != "5511999999999" {
		t.Fatalf("number = %q, want 5511999999999", got.Number)
	}
	if got.Text != "Hello" {
		t.Fatalf("text = %q, want Hello", got.Text)
	}
	if got.Delay != 1200 {
		t.Fatalf("delay = %d, want 1200", got.Delay)
	}
}

func TestSendTextMessage_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "boom"})
	}))
	defer server.Close()

	client, err := New(server.URL, "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	err = client.SendTextMessage(context.Background(), "instance_tenant_abc", "5511999999999", "Hello")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "evolution API returned status 500") {
		t.Fatalf("error = %v, want status 500", err)
	}
}

func TestSendTextMessage_EmptyArgs(t *testing.T) {
	client, err := New("http://localhost:8081", "global-key")
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	if err := client.SendTextMessage(context.Background(), "", "5511999999999", "Hello"); err == nil {
		t.Fatal("expected error for empty instance name")
	}
	if err := client.SendTextMessage(context.Background(), "instance", "", "Hello"); err == nil {
		t.Fatal("expected error for empty phone")
	}
	if err := client.SendTextMessage(context.Background(), "instance", "5511999999999", ""); err == nil {
		t.Fatal("expected error for empty message")
	}
}

func TestSendTextMessage_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	client, err := NewWithHTTPClient(server.URL, "global-key", &http.Client{Timeout: 10 * time.Millisecond})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}

	ctx := context.Background()
	err = client.SendTextMessage(ctx, "instance_tenant_abc", "5511999999999", "Hello")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("error = %v, want deadline exceeded", err)
	}
}

func assertCreateRequest(t *testing.T, r *http.Request) {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Fatalf("method = %q, want POST", r.Method)
	}
	if r.URL.Path != "/instance/create" {
		t.Fatalf("path = %q, want /instance/create", r.URL.Path)
	}
	if got := r.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	if got := r.Header.Get("apikey"); got != "global-key" {
		t.Fatalf("apikey header = %q, want global-key", got)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var payload createInstanceRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if payload.InstanceName != "instance_tenant_abc" {
		t.Fatalf("instanceName = %q, want instance_tenant_abc", payload.InstanceName)
	}
	if !payload.Qrcode {
		t.Fatal("expected qrcode to be true")
	}
	if payload.Integration != "WHATSAPP-BAILEYS" {
		t.Fatalf("integration = %q, want WHATSAPP-BAILEYS", payload.Integration)
	}
}
