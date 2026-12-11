package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()

	handleHealth(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}

func TestHandleSpinValidation(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantError  string
	}{
		{
			name:       "неверный HTTP-метод (GET вместо POST) возвращает 405",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
			wantError:  "method not allowed",
		},
		{
			name:       "невалидный JSON возвращает 400",
			method:     http.MethodPost,
			body:       `{"telegram_id": "not_a_number"`,
			wantStatus: http.StatusBadRequest,
			wantError:  "invalid json",
		},
		{
			name:       "отсутствует city или telegram_id возвращает 400",
			method:     http.MethodPost,
			body:       `{"telegram_id": 12345}`,
			wantStatus: http.StatusBadRequest,
			wantError:  "telegram_id and city required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/spin", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			handleSpin(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}
			if !strings.Contains(rec.Body.String(), tt.wantError) {
				t.Errorf("got body %q, want substring %q", rec.Body.String(), tt.wantError)
			}
		})
	}
}

func TestHandleFeedbackValidation(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{
			name:       "GET запрос вместо POST возвращает 405",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "битый JSON возвращает 400",
			method:     http.MethodPost,
			body:       `{invalid`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "пустой history_id возвращает 400",
			method:     http.MethodPost,
			body:       `{"telegram_id": 999}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/api/feedback", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			handleFeedback(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("got status %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestHandleAPIHistoryValidation(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/history", nil)
	rec := httptest.NewRecorder()

	handleAPIHistory(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 when telegram_id is missing, got %d", rec.Code)
	}
}

func TestCorsMiddleware(t *testing.T) {
	handler := cors(handleHealth)
	req := httptest.NewRequest(http.MethodOptions, "/api/health", nil)
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS preflight, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("expected CORS header '*', got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
