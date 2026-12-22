// Package events turns what happened in this service into the messages of
// services/protos and saves them in the outbox, which sends them to Kafka.
package events

import (
	"context"

	"github.com/estmaxime/parkly/services/shared/outbox"

	userv1 "github.com/estmaxime/parkly/services/protos/gen/parkly/user/v1"

	"github.com/estmaxime/parkly/services/user/internal/service"
	"github.com/estmaxime/parkly/services/user/internal/service/dto"
)

// Publisher saves the user service's events.
type Publisher struct {
	outbox *outbox.Store
}

var _ service.EventPublisher = (*Publisher)(nil)

// NewPublisher returns a Publisher that saves events in store.
func NewPublisher(store *outbox.Store) *Publisher {
	return &Publisher{outbox: store}
}

// UserDeleted tells the other services to remove what they hold of the user.
func (p *Publisher) UserDeleted(ctx context.Context, event dto.UserDeleted) error {
	userID := event.UserID.String()

	return p.outbox.Add(ctx, userID, &userv1.UserEvent{
		Event: &userv1.UserEvent_UserDeleted{
			UserDeleted: &userv1.UserDeleted{
				UserId:    userID,
				Email:     event.Email,
				FirstName: event.Firstname,
				ByAdmin:   event.ByAdmin,
			},
		},
	})
}
