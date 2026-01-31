package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"videocall/internal/domain/repositories"
	"videocall/internal/infrastructure/auth"
	"videocall/internal/infrastructure/config"
	"videocall/internal/infrastructure/push"
	"videocall/internal/infrastructure/token"

	"github.com/golang-jwt/jwt/v5"
)

type ApiUseCases struct {
	ctx               context.Context
	roomRepository    repositories.RoomRepositoryInterface
	userRepository    repositories.UserRepositoryInterface
	contactRepository repositories.ContactRepositoryInterface
	cfg               *config.Config
	jwt               *auth.JWT
	tokenService      *token.RefreshTokenService
	pushService       *push.Service
	connections       *repositories.Connections
}

func NewApiUseCases(ctx context.Context, roomRepo repositories.RoomRepositoryInterface, userRepo repositories.UserRepositoryInterface, contactRepo repositories.ContactRepositoryInterface, cfg *config.Config, jwt *auth.JWT, refreshTokenService *token.RefreshTokenService, pushService *push.Service, connections *repositories.Connections) *ApiUseCases {
	return &ApiUseCases{
		ctx:               ctx,
		roomRepository:    roomRepo,
		userRepository:    userRepo,
		contactRepository: contactRepo,
		cfg:               cfg,
		jwt:               jwt,
		tokenService:      refreshTokenService,
		pushService:       pushService,
		connections:       connections,
	}
}

func (s *ApiUseCases) writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		log.Printf("writeJSON error: %v", err)
		return
	}
}

func (s *ApiUseCases) validateAuthHeader(r *http.Request) (*jwt.Token, *auth.Claims, error) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, nil, fmt.Errorf("missing bearer token")
	}

	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

	return s.jwt.GetToken(tokenStr)
}
