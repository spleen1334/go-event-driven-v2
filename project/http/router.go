package http

import (
	"net/http"

	libHttp "github.com/ThreeDotsLabs/go-event-driven/v2/common/http"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/labstack/echo/v4"
)

func NewHttpRouter(
	eventBus *cqrs.EventBus,
	commandBus *cqrs.CommandBus,
	ticketsRepository TicketsRepository,
	opsBookingReadModel OpsBookingReadModel,
	showsRepository ShowsRepository,
	bookingsRepository BookingsRepository,
) *echo.Echo {
	e := libHttp.NewEcho()

	e.GET("/health", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	handler := Handler{
		eventBus:            eventBus,
		commandBus:          commandBus,
		ticketsRepo:         ticketsRepository,
		opsBookingReadModel: opsBookingReadModel,
		showsRepository:     showsRepository,
		bookingsRepository:  bookingsRepository,
	}

	e.POST("/tickets-status", handler.PostTicketsStatus)

	e.PUT("/ticket-refund/:ticket_id", handler.PutTicketRefund)
	e.GET("/tickets", handler.GetTickets)
	e.POST("/book-tickets", handler.PostBookTickets)

	e.POST("/shows", handler.PostShows)

	e.GET("/ops/bookings", handler.GetOpsTickets)
	e.GET("/ops/bookings/:id", handler.GetOpsTicket)

	return e
}
