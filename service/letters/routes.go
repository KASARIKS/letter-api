package letters

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/kasariks/letter_api/types"
	"github.com/kasariks/letter_api/utils"
)

type Handler struct {
	store types.LetterStore
}

func NewHanlder(store types.LetterStore) *Handler {
	return &Handler{
		store: store,
	}
}

func (h *Handler) RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("GET /getletter", h.GetLetter)
	router.HandleFunc("POST /createletter", h.CreateLetter)
}

func (h *Handler) CreateLetter(w http.ResponseWriter, r *http.Request) {
	var letterPayload types.CreateLetterPayload
	if err := utils.GetJSON(r, &letterPayload); err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}

	err := h.store.CreateLetter(&types.Letter{
		Name:     letterPayload.Name,
		IsLetter: letterPayload.IsLetter,
	})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, nil)
}

func (h *Handler) GetLetter(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("id") == "" {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("missing id"))
		return
	}

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err)
		return
	}

	letter, err := h.store.GetLetter(id)
	if err == sql.ErrNoRows {
		utils.WriteError(w, http.StatusBadRequest, fmt.Errorf("letter has been not found"))
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	utils.WriteJSON(w, http.StatusAccepted, letter)
}
