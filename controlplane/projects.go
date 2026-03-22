package controlplane

import "context"

// ProjectsService handles project operations.
type ProjectsService struct {
	client *Client
}

// UpdateProjectParams are the parameters for updating a project.
type UpdateProjectParams struct {
	Name   *string        `json:"name,omitempty"`
	Config *ProjectConfig `json:"config,omitempty"`
}

// Get retrieves a project by ID.
func (s *ProjectsService) Get(ctx context.Context, projectID string) (*Project, error) {
	var resp struct {
		Data Project `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects/"+projectID, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Update updates a project.
func (s *ProjectsService) Update(ctx context.Context, projectID string, params UpdateProjectParams) (*Project, error) {
	var resp struct {
		Data Project `json:"data"`
	}
	err := s.client.do(ctx, "PATCH", "/projects/"+projectID, params, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// List lists all projects for the account.
func (s *ProjectsService) List(ctx context.Context) ([]Project, error) {
	var resp struct {
		Data []Project `json:"data"`
	}
	err := s.client.do(ctx, "GET", "/projects", nil, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data, nil
}
