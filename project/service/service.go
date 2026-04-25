package service

import (
	"context"
	"errors"
	stdHTTP "net/http"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/labstack/echo/v4"

	ticketsHttp "tickets/http"
	"tickets/worker"
)

type Service struct {
	echoRouter      *echo.Echo
	publisher       message.Publisher
	receiptsSub     message.Subscriber
	spreadSub       message.Subscriber
	spreadsheetsAPI worker.SpreadsheetsAPI
	receiptsService worker.ReceiptsService
}

func New(
	spreadsheetsAPI worker.SpreadsheetsAPI,
	receiptsService worker.ReceiptsService,
	publisher message.Publisher,
	receiptsSub message.Subscriber,
	spreadSub message.Subscriber,
) Service {
	echoRouter := ticketsHttp.NewHttpRouter(publisher, spreadSub, receiptsSub)

	return Service{
		echoRouter:      echoRouter,
		publisher:       publisher,
		spreadSub:       spreadSub,
		receiptsSub:     receiptsSub,
		spreadsheetsAPI: spreadsheetsAPI,
		receiptsService: receiptsService,
	}
}

func (s Service) Run(ctx context.Context) error {
	err := s.echoRouter.Start(":8080")
	if err != nil && !errors.Is(err, stdHTTP.ErrServerClosed) {
		return err
	}

	go func() {
		messages, err := s.receiptsSub.Subscribe(context.Background(), "issue-receipt")
		if err != nil {
			panic(err)
		}

		for msg := range messages {
			err := s.receiptsService.IssueReceipt(context.Background(), string(msg.Payload))
			if err != nil {
				msg.Nack()
			}
			msg.Ack()
		}
	}()

	go func() {
		messages, err := s.spreadSub.Subscribe(context.Background(), "append-to-tracker")
		if err != nil {
			panic(err)
		}

		for msg := range messages {
			err := s.spreadsheetsAPI.AppendRow(context.Background(), "tickets-to-print", []string{string(msg.Payload)})
			if err != nil {
				msg.Nack()
			}
			msg.Ack()
		}
	}()

	return nil
}
