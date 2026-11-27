package analytics

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"shortlink/internal/domain"
	"shortlink/internal/events"
)

type Processor struct {
	db *gorm.DB
}

func NewProcessor(db *gorm.DB) *Processor {
	return &Processor{db: db}
}

func (p *Processor) Process(ctx context.Context, event events.ClickEvent) error {
	return p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		stored := domain.ClickEvent{
			EventID:    event.EventID,
			LinkID:     event.LinkID,
			Code:       event.Code,
			OwnerID:    event.OwnerID,
			OccurredAt: event.OccurredAt,
			RequestID:  event.RequestID,
			IPHash:     event.IPHash,
			UserAgent:  event.UserAgent,
			Referer:    event.Referer,
		}
		result := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "event_id"}},
			DoNothing: true,
		}).Create(&stored)
		if result.Error != nil {
			return fmt.Errorf("store click event: %w", result.Error)
		}
		if result.RowsAffected == 0 {
			return nil
		}

		day := event.OccurredAt.UTC().Format("2006-01-02")
		aggregate := domain.ClickAggregate{
			LinkID:     event.LinkID,
			Day:        day,
			ClickCount: 1,
		}
		err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "link_id"}, {Name: "day"}},
			DoUpdates: clause.Assignments(map[string]any{
				"click_count": gorm.Expr("click_aggregates.click_count + 1"),
				"updated_at":  time.Now().UTC(),
			}),
		}).Create(&aggregate).Error
		if err != nil {
			return fmt.Errorf("update click aggregate: %w", err)
		}
		return nil
	})
}
