package calendar

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListMeetingsInput struct {
	MaxResults int `json:"max_results,omitempty" jsonschema:"maximum number of meetings to return (default 10)"`
	DaysAhead  int `json:"days_ahead,omitempty" jsonschema:"how many days ahead to search (default 7)"`
}

type ListMeetingsOutput struct {
	Meetings []Meeting `json:"meetings" jsonschema:"upcoming calendar events"`
	Count    int       `json:"count" jsonschema:"number of meetings returned"`
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListMeetings(ctx context.Context, req *mcp.CallToolRequest, input ListMeetingsInput) (
	*mcp.CallToolResult,
	ListMeetingsOutput,
	error,
) {
	meetings, err := h.svc.ListMeetings(ctx, input.MaxResults, input.DaysAhead)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: fmt.Sprintf("failed to list meetings: %v", err)},
			},
			IsError: true,
		}, ListMeetingsOutput{}, nil
	}

	return nil, ListMeetingsOutput{
		Meetings: meetings,
		Count:    len(meetings),
	}, nil
}
