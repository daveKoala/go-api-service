package users

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupMux() *http.ServeMux {
	store := NewStore()
	service := NewService(store)
	handler := NewHandler(service)

	mux := http.NewServeMux()
	RegisterRoutes(mux, handler)
	return mux
}

func TestUser_CreateThenGetByID(t *testing.T) {
	mux := setupMux()

	createBody := []byte(`{"name":"Dave","email":"dave@example.com","age":41}`)
	createReq := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader(createBody))
	createRes := httptest.NewRecorder()
	mux.ServeHTTP(createRes, createReq)

	if createRes.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", createRes.Code)
	}

	var created User
	if err := json.Unmarshal(createRes.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to decode create response: %v", err)
	}

	if created.ID != 1 {
		t.Fatalf("expected created user id 1, got %d", created.ID)
	}
	if created.Name != "Dave" || created.Email != "dave@example.com" || created.Age != 41 {
		t.Fatalf("unexpected created user payload: %+v", created)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/user/1", nil)
	getRes := httptest.NewRecorder()
	mux.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", getRes.Code)
	}

	var fetched User
	if err := json.Unmarshal(getRes.Body.Bytes(), &fetched); err != nil {
		t.Fatalf("failed to decode get response: %v", err)
	}

	if fetched != created {
		t.Fatalf("expected fetched user %+v, got %+v", created, fetched)
	}
}

func TestUser_DeleteByID(t *testing.T) {
	mux := setupMux()

	createReq := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader([]byte(`{"name":"Jane","email":"jane@example.com","age":35}`)))
	createRes := httptest.NewRecorder()
	mux.ServeHTTP(createRes, createReq)
	if createRes.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", createRes.Code)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, "/user/1", nil)
	deleteRes := httptest.NewRecorder()
	mux.ServeHTTP(deleteRes, deleteReq)
	if deleteRes.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", deleteRes.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/user/1", nil)
	getRes := httptest.NewRecorder()
	mux.ServeHTTP(getRes, getReq)
	if getRes.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 after delete, got %d", getRes.Code)
	}
}

func TestUser_CreateValidation(t *testing.T) {
	mux := setupMux()

	createReq := httptest.NewRequest(http.MethodPost, "/user", bytes.NewReader([]byte(`{"name":"","email":"x@example.com","age":0}`)))
	createRes := httptest.NewRecorder()
	mux.ServeHTTP(createRes, createReq)

	if createRes.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", createRes.Code)
	}
}
