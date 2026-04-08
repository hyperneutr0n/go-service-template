package user

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"

	"github.com/hyperneutr0n/go-service-template/internal/auth"
	"github.com/hyperneutr0n/go-service-template/internal/response"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request) error {
	type request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	req := request{}
	if err := decoder.Decode(&req); err != nil {
		return response.InvalidJSON()
	}

	validationErrors := make(map[string]string)
	if req.Username == "" {
		validationErrors["username"] = "Username is required"
	}
	if req.Password == "" {
		validationErrors["password"] = "Password is required"
	}
	if len(validationErrors) > 0 {
		return response.InvalidRequestData(validationErrors)
	}

	loginResult, err := h.svc.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		return err
	}

	return response.SendJSON(w, http.StatusOK, loginResult)
}

func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) error {
	type request struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	req := request{}
	if err := decoder.Decode(&req); err != nil {
		return response.InvalidJSON()
	}

	validationErrors := make(map[string]string)
	if req.Username == "" {
		validationErrors["username"] = "Username is required"
	}
	if req.Password == "" {
		validationErrors["password"] = "Password is required"
	}
	if req.Email == "" {
		validationErrors["email"] = "Email is required"
	}
	if !emailRegex.MatchString(req.Email) {
		validationErrors["email"] = "Invalid email"
	}
	if len(validationErrors) > 0 {
		return response.InvalidRequestData(validationErrors)
	}

	registerResult, err := h.svc.Register(
		r.Context(),
		req.Email,
		req.Username,
		req.Password,
	)
	if err != nil {
		return err
	}
	return response.SendJSON(w, 201, registerResult)
}

func (h *Handler) HandleRefresh(w http.ResponseWriter, r *http.Request) error {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return response.NewAPIErr(
			http.StatusUnauthorized,
			fmt.Errorf("error getting refresh token from header: %w", err),
		)
	}

	refreshResult, err := h.svc.Refresh(r.Context(), refreshToken)
	if err != nil {
		return err
	}

	return response.SendJSON(w, http.StatusOK, refreshResult)
}

func (h *Handler) HandleRevoke(w http.ResponseWriter, r *http.Request) error {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return response.NewAPIErr(
			http.StatusUnauthorized,
			fmt.Errorf("error getting refresh token from header: %w", err),
		)
	}

	if err := h.svc.Revoke(r.Context(), refreshToken); err != nil {
		return err
	}

	return response.SendJSON(w, http.StatusNoContent, nil)
}
