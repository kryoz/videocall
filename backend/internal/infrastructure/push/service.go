package push

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
	"videocall/internal/domain/repositories"

	webpush "github.com/SherClockHolmes/webpush-go"
)

type Service struct {
	vapidPublicKey  string
	vapidPrivateKey string
	userRepo        repositories.UserRepositoryInterface
	ttl             time.Duration
}

type NotificationPayload struct {
	Title              string                 `json:"title"`
	Body               string                 `json:"body"`
	Icon               string                 `json:"icon,omitempty"`
	Tag                string                 `json:"tag,omitempty"`
	Vibrate            bool                   `json:"vibrate,omitempty"`
	Actions            []interface{}          `json:"actions,omitempty"`
	RequireInteraction bool                   `json:"require_interaction,omitempty"`
	Renotify           bool                   `json:"renotify,omitempty"`
	Data               map[string]interface{} `json:"data,omitempty"`
}

func NewService(publicKey, privateKey string, userRepo repositories.UserRepositoryInterface, ttl time.Duration) *Service {
	return &Service{
		vapidPublicKey:  publicKey,
		vapidPrivateKey: privateKey,
		userRepo:        userRepo,
		ttl:             ttl,
	}
}

func (s *Service) SendNotification(userID string, payload NotificationPayload) error {
	user, err := s.userRepo.GetUser(userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	if user.PushSubscription == nil {
		return fmt.Errorf("user has no push subscription")
	}

	// Convert to webpush subscription format
	sub := &webpush.Subscription{
		Endpoint: user.PushSubscription.Endpoint,
		Keys: webpush.Keys{
			P256dh: user.PushSubscription.Keys.P256dh,
			Auth:   user.PushSubscription.Keys.Auth,
		},
	}

	// Marshal payload
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Send notification
	resp, err := webpush.SendNotification(payloadBytes, sub, &webpush.Options{
		VAPIDPublicKey:  s.vapidPublicKey,
		VAPIDPrivateKey: s.vapidPrivateKey,
		TTL:             int(s.ttl.Seconds()),
	})

	if err != nil {
		log.Printf("failed to send push notification to %s (%s): %v", user.Username, userID, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		log.Printf("push notification failed with status %d for user %s (%s)", resp.StatusCode, user.Username, userID)

		// If subscription is invalid, remove it
		if resp.StatusCode == 404 || resp.StatusCode == 410 {
			_ = s.userRepo.RemovePushSubscription(userID)
		}

		return fmt.Errorf("%d", resp.StatusCode)
	}

	log.Printf("✅ Push notification sent to %s (%s)", user.Username, userID)
	return nil
}

func (s *Service) NotifyRoomInvite(inviterUsername, invitedUserID, roomID string) error {
	return s.SendNotification(invitedUserID, NotificationPayload{
		Title:              fmt.Sprintf("%s приглашает вас на звонок", inviterUsername),
		Body:               fmt.Sprintf("Кликните и если %s нет - подождите немного!", inviterUsername),
		Icon:               "/web-app-manifest-192x192.png",
		Vibrate:            true,
		RequireInteraction: true,
		Tag:                "incoming-call",
		//Actions: []interface{}{
		//	map[string]string{"action": "accept", "title": "Принять"},
		//	map[string]string{"action": "decline", "title": "Отклонить"},
		//},
		Data: map[string]interface{}{
			"type":   "room_invite",
			"roomId": roomID,
		},
	})
}

func (s *Service) NotifyUserJoined(creatorUserID, joinerUsername, roomID string) error {
	return s.SendNotification(creatorUserID, NotificationPayload{
		Title:              fmt.Sprintf("%s уже на звонке", joinerUsername),
		Body:               fmt.Sprintf("Заходите скорее на звонок - %s ждёт вас!", joinerUsername),
		Icon:               "/web-app-manifest-192x192.png",
		Tag:                "incoming-call",
		Vibrate:            true,
		RequireInteraction: true,
		Data: map[string]interface{}{
			"type":   "user_joined",
			"roomId": roomID,
		},
	})
}

func (s *Service) GetPublicKey() string {
	return s.vapidPublicKey
}
