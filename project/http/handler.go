package http

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/components/cqrs"

	"tickets/entities"
)

type Handler struct {
	eventBus            *cqrs.EventBus
	commandBus          *cqrs.CommandBus
	ticketsRepo         TicketsRepository
	opsBookingReadModel OpsBookingReadModel
	showsRepository     ShowsRepository
	bookingsRepository  BookingsRepository
}

type TicketsRepository interface {
	FindAll(ctx context.Context) ([]entities.Ticket, error)
}

type ShowsRepository interface {
	AddShow(ctx context.Context, show entities.Show) error
}

type OpsBookingReadModel interface {
	AllBookings(receiptIssueDateFilter string) ([]entities.OpsBooking, error)
	ReservationReadModel(ctx context.Context, id string) (entities.OpsBooking, error)
}
