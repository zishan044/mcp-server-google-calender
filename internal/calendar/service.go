package calendar

import (
	"context"
	"fmt"
	"time"

	"github.com/zishan044/mcp-server-google-calender/internal/config"
	"github.com/zishan044/mcp-server-google-calender/internal/googleauth"
	calendarapi "google.golang.org/api/calendar/v3"
)

type Meeting struct {
	Summary     string `json:"summary"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	Link        string `json:"link,omitempty"`
	Status      string `json:"status,omitempty"`
}

type Service struct {
	api        *calendarapi.Service
	calendarID string
}

func NewService(ctx context.Context, cfg *config.Config) (*Service, error) {
	api, err := googleauth.NewCalendarService(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &Service{
		api:        api,
		calendarID: cfg.GoogleCalendarID,
	}, nil
}

func (s *Service) ListMeetings(ctx context.Context, maxResults, daysAhead int) ([]Meeting, error) {
	if maxResults <= 0 {
		maxResults = 10
	}
	if daysAhead <= 0 {
		daysAhead = 7
	}

	now := time.Now()
	timeMin := now.Format(time.RFC3339)
	timeMax := now.AddDate(0, 0, daysAhead).Format(time.RFC3339)

	events, err := s.api.Events.List(s.calendarID).
		Context(ctx).
		ShowDeleted(false).
		SingleEvents(true).
		TimeMin(timeMin).
		TimeMax(timeMax).
		MaxResults(int64(maxResults)).
		OrderBy("startTime").
		Do()
	if err != nil {
		return nil, fmt.Errorf("list calendar events: %w", err)
	}

	meetings := make([]Meeting, 0, len(events.Items))
	for _, item := range events.Items {
		start := item.Start.DateTime
		if start == "" {
			start = item.Start.Date
		}
		end := item.End.DateTime
		if end == "" {
			end = item.End.Date
		}

		meetings = append(meetings, Meeting{
			Summary:     item.Summary,
			Start:       start,
			End:         end,
			Location:    item.Location,
			Description: item.Description,
			Link:        item.HtmlLink,
			Status:      item.Status,
		})
	}

	return meetings, nil
}
