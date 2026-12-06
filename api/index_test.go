package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"lab-borrow/backend/models"
)

func TestHandlerRoutesVercelRewriteAndPreservesQuery(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/index?__route=borrowings%2Fhistory&borrower_id=1",
		nil,
	)
	response := httptest.NewRecorder()

	Handler(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.Code, response.Body)
	}

	var borrowings []models.Borrowing
	if err := json.NewDecoder(response.Body).Decode(&borrowings); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(borrowings) != 1 || borrowings[0].BorrowerID != 1 {
		t.Fatalf("expected one borrowing for borrower 1, got %#v", borrowings)
	}
}
