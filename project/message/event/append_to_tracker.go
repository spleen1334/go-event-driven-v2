package event

import (
	"context"
	"log/slog"
	"tickets/entities"
)

func (h Handler) AppendToTracker(ctx context.Context, event entities.TicketBookingConfirmed) error {
	slog.Info("Appending ticket to the tracker")
	// ...
}
