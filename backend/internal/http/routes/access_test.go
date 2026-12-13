package routes

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sbalak/alongside/backend/internal/config"
	"github.com/sbalak/alongside/backend/internal/family"
	"github.com/sbalak/alongside/backend/internal/journal"
	"github.com/sbalak/alongside/backend/internal/lessons"
	"github.com/sbalak/alongside/backend/internal/mail"
	"github.com/sbalak/alongside/backend/internal/topics"
)

func TestAnotherFamilyCannotReadAChild(t *testing.T) {
	handler := testHandler()
	owner := register(t, handler, "owner@example.com", "password123")
	other := register(t, handler, "other@example.com", "password123")
	created := request(t, handler, http.MethodPost, "/api/v1/children", owner, `{"name":"Ada","dateOfBirth":"2020-06-01"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d body = %s", created.Code, created.Body.String())
	}
	var payload struct {
		Data struct {
			Child struct {
				ID string `json:"id"`
			} `json:"child"`
		} `json:"data"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	denied := request(t, handler, http.MethodGet, "/api/v1/children/"+payload.Data.Child.ID, other, "")
	if denied.Code != http.StatusNotFound {
		t.Fatalf("other family status = %d body = %s", denied.Code, denied.Body.String())
	}
	listed := request(t, handler, http.MethodGet, "/api/v1/children", other, "")
	if listed.Code != http.StatusOK || strings.Contains(listed.Body.String(), payload.Data.Child.ID) {
		t.Fatalf("other family list = %d %s", listed.Code, listed.Body.String())
	}
}

func TestChildrenRequireASession(t *testing.T) {
	handler := testHandler()
	response := request(t, handler, http.MethodGet, "/api/v1/children", "", "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", response.Code)
	}
}

func testHandler() http.Handler {
	service := family.NewService(family.NewMemoryStore())
	topicStore := topics.NewMemoryStore()
	topicSvc := topics.NewService(topicStore, service)
	lessonSvc := lessons.NewService(lessons.NewMemoryStore(), topicStore, lessons.MockGenerator{}, "v1")
	journalSvc := journal.NewService(journal.NewMemoryStore(), service)
	return New(config.Config{
		AppEnv:         "development",
		DevAuthEnabled: true,
		AppPublicURL:   "http://localhost:8082",
		EmailProvider:  "console",
		CORSOrigins:    []string{"http://localhost:8082"},
	}, nil, service, topicSvc, lessonSvc, journalSvc, mail.ConsoleSender{})
}

func register(t *testing.T, handler http.Handler, email, password string) string {
	t.Helper()
	response := request(t, handler, http.MethodPost, "/api/v1/auth/register", "", `{"email":"`+email+`","password":"`+password+`","timeZone":"UTC"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("register %s status = %d body = %s", email, response.Code, response.Body.String())
	}
	var payload struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.Token == "" {
		t.Fatal("missing token")
	}
	return payload.Data.Token
}

func request(t *testing.T, handler http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
