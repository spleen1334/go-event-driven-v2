package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/ThreeDotsLabs/go-event-driven/v2/common/clients"
	"github.com/ThreeDotsLabs/go-event-driven/v2/common/log"
	"github.com/ThreeDotsLabs/watermill"

	"tickets/adapters"
	"tickets/message"
	"tickets/service"
)

func main() {
	log.Init(slog.LevelInfo)
	logger := watermill.NewSlogLogger(nil)

	apiClients, err := clients.NewClients(os.Getenv("GATEWAY_ADDR"), nil)
	if err != nil {
		panic(err)
	}

	spreadsheetsAPI := adapters.NewSpreadsheetsAPIClient(apiClients)
	receiptsService := adapters.NewReceiptsServiceClient(apiClients)

	rdb := message.NewRedisClient(os.Getenv("REDIS_ADDR"))
	publisher := message.NewRedisPublisher(rdb, logger)
	ticketSub := message.NewRedisSubscriber(rdb, logger, "spreadsheet-service")
	issueSub := message.NewRedisSubscriber(rdb, logger, "receipts-service")

	err = service.New(
		spreadsheetsAPI,
		receiptsService,
		publisher,
		ticketSub,
		issueSub,
	).Run(context.Background())
	if err != nil {
		panic(err)
	}
}
