package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetupRouter(t *testing.T) {
	handler := SetupRouter()

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
	}{
		{
			name:           "Root endpoint returns 200",
			method:         http.MethodGet,
			path:           "/",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Unknown route returns 404",
			method:         http.MethodGet,
			path:           "/rota-inexistente",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "POST to root returns 405",
			method:         http.MethodPost,
			path:           "/",
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rr := httptest.NewRecorder()

			handler.ServeHTTP(rr, req)

			if rr.Code != tc.expectedStatus {
				t.Errorf("%s %s: expected status %d, got %d", tc.method, tc.path, tc.expectedStatus, rr.Code)
			}
		})
	}
}
