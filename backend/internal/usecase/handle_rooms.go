package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"videocall/internal/domain/entity"

	"github.com/google/uuid"
)

// MaxRoomUsers Only 2 users in a room tested so far
const MaxRoomUsers = 2

type InviteRequest struct {
	InvitedUsername string `json:"invited_username"`
}

func (s *ApiUseCases) HandleCreateRoom(w http.ResponseWriter, r *http.Request) {
	oldJwt, claims, err := s.validateAuthHeader(r)
	if err != nil || !oldJwt.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	roomID := strings.Replace(uuid.NewString(), "-", "", -1)
	s.roomRepository.AddRoom(roomID, claims.UserID)

	//refresh token to add roomID
	jwtStr, _, err := s.jwt.Issue(claims.UserID, claims.Username, roomID)
	if err != nil {
		log.Printf("failed to generate token: %v", err)
		http.Error(w, "cannot issue jwt", http.StatusInternalServerError)
		return
	}

	log.Printf("User %s (%s) created room %s", claims.Username, claims.UserID, roomID)

	s.writeJSON(w, map[string]string{
		"room_id":  roomID,
		"jwt":      jwtStr,
		"join_url": "/join/" + roomID,
	})
}

func (s *ApiUseCases) HandleJoinRoom(w http.ResponseWriter, r *http.Request) {
	jwtTok, claims, err := s.validateAuthHeader(r)
	if err != nil || !jwtTok.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "room not specified", http.StatusBadRequest)
		return
	}
	roomID := parts[3]

	room, ok := s.roomRepository.GetRoom(roomID)
	if !ok {
		http.Error(w, fmt.Sprintf("room not found %s", roomID), http.StatusNotFound)
		return
	}

	if len(s.connections.WsClients) > MaxRoomUsers-1 {
		http.Error(w, "room already full", http.StatusNotAcceptable)
		return
	}

	// Обновляем jwt, чтобы он стал содержать RoomID
	jwtStr, _, err := s.jwt.Issue(claims.UserID, claims.Username, roomID)
	if err != nil {
		log.Printf("failed to generate token: %v", err)
		http.Error(w, "cannot issue jwt", http.StatusInternalServerError)
		return
	}

	// Обновляем метку времени комнаты, чтобы продлить время её жизни
	s.roomRepository.RefreshRoom(roomID)

	if room.CreatorUserID != claims.UserID {
		go func() {
			// Обновляем метку времени в контакт-листах
			err := s.contactRepository.UpdateCalledAt(room.CreatorUserID, claims.UserID)
			if err != nil {
				log.Printf("failed to update contact called_at: %v", err)
			}
			err = s.contactRepository.UpdateCalledAt(claims.UserID, room.CreatorUserID)
			if err != nil {
				log.Printf("failed to update contact called_at: %v", err)
			}
			// Отсылаем оповещение создателю комнаты если он не в онлайне
			if _, exist := s.connections.WsClients[room.CreatorUserID]; !exist && s.pushService != nil {
				creator, err := s.userRepository.GetUser(room.CreatorUserID)
				if err == nil && creator.PushSubscription != nil {
					if err := s.pushService.NotifyUserJoined(room.CreatorUserID, claims.Username, roomID); err != nil {
						log.Printf("Failed to send join notification: %v", err)
					}
				}
			}
		}()
	}

	log.Printf("User %s (%s) joined room %s", claims.Username, claims.UserID, roomID)

	s.writeJSON(w, map[string]string{
		"jwt": jwtStr,
	})
}

func (s *ApiUseCases) HandleInviteToRoom(w http.ResponseWriter, r *http.Request) {
	jwtTok, claims, err := s.validateAuthHeader(r)
	if err != nil || !jwtTok.Valid {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "room not specified", http.StatusBadRequest)
		return
	}
	roomID := parts[3]

	var req InviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.InvitedUsername == "" {
		http.Error(w, "invited_username required", http.StatusBadRequest)
		return
	}

	_, ok := s.roomRepository.GetRoom(roomID)
	if !ok {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}

	invitedUser, err := s.userRepository.GetUserByUsername(entity.UsernameNormalize(req.InvitedUsername))
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	if invitedUser.PushSubscription == nil {
		http.Error(w, "user has no push subscription", http.StatusBadRequest)
		return
	}

	if s.pushService != nil {
		if err := s.pushService.NotifyRoomInvite(claims.Username, invitedUser.ID, roomID); err != nil {
			log.Printf("failed to send invite notification with code: %v", err)
			if errors.Is(err, fmt.Errorf("410")) {
				s.writeJSON(w, map[string]string{
					"status": "refresh_needed",
				})
				return
			}
			http.Error(w, "Failed to send notification", http.StatusInternalServerError)
			return
		}
	}

	log.Printf("✅ Invite sent from %s to %s for room %s", claims.Username, req.InvitedUsername, roomID)

	s.writeJSON(w, map[string]string{
		"status": "invited",
	})
}
