package repositories

import (
	"context"
	"time"
	"videocall/internal/infrastructure/config"
)

func HandleObsoleteRooms(ctx context.Context, rs RoomRepositoryInterface, conf config.RoomConfig) {
	go func() {
		ticker := time.NewTicker(conf.CleanInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				rs.CleanRooms(conf.TTL)
			}
		}
	}()
}
