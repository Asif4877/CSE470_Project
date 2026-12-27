package apperrors

import (
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestHTTPStatusMapsKinds(t *testing.T) {
	cases := map[Kind]int{
		KindValidation:   http.StatusBadRequest,
		KindUnauthorized: http.StatusUnauthorized,
		KindForbidden:    http.StatusForbidden,
		KindNotFound:     http.StatusNotFound,
		KindConflict:     http.StatusConflict,
	}
	for kind, want := range cases {
		got, msg, ok := HTTPStatus(&Error{Kind: kind, Message: "m"})
		if got != want || msg != "m" || !ok {
			t.Fatalf("kind %d: got %d %q %v, want %d", kind, got, msg, ok, want)
		}
	}
}

func TestHTTPStatusUnwrapsAndHidesInternalErrors(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", NotFound("job not found"))
	if status, _, ok := HTTPStatus(wrapped); status != http.StatusNotFound || !ok {
		t.Fatalf("wrapped error not unwrapped: %d %v", status, ok)
	}

	status, msg, ok := HTTPStatus(errors.New("pq: connection refused to 10.0.0.1"))
	if status != http.StatusInternalServerError || ok {
		t.Fatalf("internal error should map to 500, got %d", status)
	}
	if msg == "pq: connection refused to 10.0.0.1" {
		t.Fatal("internal error details must not be exposed to the client")
	}
}
