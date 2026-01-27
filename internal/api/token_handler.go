package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/arkarwebdev/go-fundamentals/internal/store"
	"github.com/arkarwebdev/go-fundamentals/internal/tokens"
	"github.com/arkarwebdev/go-fundamentals/internal/utils"
)

type TokenHandler struct {
	tokenStore store.TokenStore
	userStore  store.UserStore
	logger     *log.Logger
}

func NewTokenHandler(tokenStore store.TokenStore, userStore store.UserStore, logger *log.Logger) *TokenHandler {
	return &TokenHandler{
		tokenStore: tokenStore,
		userStore:  userStore,
		logger:     logger,
	}
}

type createTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *TokenHandler) HandleTokenCreate(w http.ResponseWriter, r *http.Request) {
	var req createTokenRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		s.logger.Printf("ERROR: create token handler request -> %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Payload{"error": "ivaild request payload"})
		return
	}

	user, err := s.userStore.GetUserByUsername(req.Username)
	if err != nil || user == nil {
		s.logger.Printf("ERROR: create token handler / getUserByUsername -> %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Payload{"error": "internal server error"})
		return
	}

	isMatch, err := user.PasswordHash.Match(req.Password)
	if err != nil {
		s.logger.Printf("ERROR: create token handler / passwordMatching -> %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Payload{"error": "internal server error"})
		return
	}

	if !isMatch {
		utils.WriteJSON(w, http.StatusUnauthorized, utils.Payload{"error": "invaild credentials"})
		return
	}

	token, err := s.tokenStore.CreateToken(user.ID, 24*time.Hour, tokens.ScopeAuth)
	if err != nil {
		s.logger.Printf("ERROR: create token handler / creating token -> %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Payload{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusCreated, utils.Payload{"token": token})
}
