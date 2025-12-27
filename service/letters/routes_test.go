package letters

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kasariks/letter_api/types"
)

func TestLetterServiceHandlers(t *testing.T) {
	letterStore := mockLetterStore{}
	letterHandlers := NewHanlder(&letterStore)

	t.Run("create letter", func(t *testing.T) {
		letter := &types.Letter{
			ID:       1,
			Name:     "A",
			IsLetter: true,
		}

		marshalled, err := json.Marshal(letter)
		if err != nil {
			t.Fatal(err)
		}

		req, err := http.NewRequest(http.MethodPost, "/createletter", bytes.NewBuffer(marshalled))
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := http.NewServeMux()

		router.HandleFunc("/createletter", letterHandlers.CreateLetter)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status code %d, got %d", http.StatusCreated, rr.Code)
		}
	})

	t.Run("get a non-existing letter", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/getletter?id=2", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := http.NewServeMux()

		router.HandleFunc("/getletter", letterHandlers.GetLetter)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status code %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})

	t.Run("get an existing letter", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodGet, "/getletter?id=1", nil)
		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := http.NewServeMux()

		router.HandleFunc("/getletter", letterHandlers.GetLetter)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusAccepted {
			t.Errorf("expected status code %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})
}

type mockLetterStore struct{}

func (m *mockLetterStore) GetLetter(id int) (*types.Letter, error) {
	if id == 1 {
		return &types.Letter{
			ID:       1,
			Name:     "A",
			IsLetter: true,
		}, nil
	}

	return nil, sql.ErrNoRows
}

func (m *mockLetterStore) CreateLetter(letter *types.Letter) error {
	return nil
}
