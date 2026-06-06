package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zishan044/mcp-server-google-calender/internal/calendar"
	"github.com/zishan044/mcp-server-google-calender/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	svc, err := calendar.NewService(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	handler := calendar.NewHandler(svc)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "google-calendar",
		Version: "v1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_meetings",
		Description: "List upcoming meetings from Google Calendar",
	}, handler.ListMeetings)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
