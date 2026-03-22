package postille

import "context"

// EventsService handles event retrieval.
type EventsService struct {
	client *Client
}

// EventPage represents a paginated list of events.
type EventPage struct {
	Data    []Event `json:"data"`
	Cursor  string  `json:"cursor"`
	HasMore bool    `json:"has_more"`
}

// List lists events for the project.
func (s *EventsService) List(ctx context.Context) (*EventPage, error) {
	var resp EventPage
	err := s.client.do(ctx, "GET", "/events", nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves an event by ID.
func (s *EventsService) Get(ctx context.Context, eventID string) (*Event, error) {
	var resp struct {
		Data Event `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/events/"+eventID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}
