package connectors

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"

	"methys/internal/tools"
)

// Connector represents a cloud service integration.
type Connector struct {
	Name        string
	Description string
	Icon        string // emoji or icon name
	// OAuth
	AuthURL      string
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
	// Tools this connector provides to the agent
	Tools []tools.Tool
	// Health check — called when displaying connector status
	HealthCheck func(ctx context.Context, token string) (bool, error)
}

// Registry manages all connectors
type Registry struct {
	connectors map[string]*Connector
	db         *sql.DB
	logger     *slog.Logger
}

func NewRegistry(db *sql.DB, logger *slog.Logger) *Registry {
	return &Registry{
		connectors: make(map[string]*Connector),
		db:         db,
		logger:     logger,
	}
}

func (r *Registry) Register(c *Connector) {
	r.connectors[c.Name] = c
}

func (r *Registry) Get(name string) (*Connector, bool) {
	c, ok := r.connectors[name]
	return c, ok
}

func (r *Registry) All() []*Connector {
	list := make([]*Connector, 0, len(r.connectors))
	for _, c := range r.connectors {
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list
}

// ConnectorStatus represents the current state of a connector for display
type ConnectorStatus struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Connected   bool   `json:"connected"`
	Healthy     bool   `json:"healthy"`
}

// Status returns the status of all connectors
func (r *Registry) Status(ctx context.Context) []ConnectorStatus {
	var statuses []ConnectorStatus
	for _, c := range r.connectors {
		token, err := r.getToken(c.Name)
		connected := err == nil && token != ""
		healthy := false
		if connected && c.HealthCheck != nil {
			h, err := c.HealthCheck(ctx, token)
			healthy = err == nil && h
		}
		statuses = append(statuses, ConnectorStatus{
			Name:        c.Name,
			Description: c.Description,
			Icon:        c.Icon,
			Connected:   connected,
			Healthy:     healthy,
		})
	}
	sort.Slice(statuses, func(i, j int) bool { return statuses[i].Name < statuses[j].Name })
	return statuses
}

// StoreToken saves an OAuth token for a connector
func (r *Registry) StoreToken(name, token string) error {
	_, err := r.db.Exec(
		"INSERT INTO connector_tokens (name, token, created_at) VALUES (?, ?, datetime('now')) ON CONFLICT(name) DO UPDATE SET token = ?, updated_at = datetime('now')",
		name, token, token,
	)
	return err
}

// GetToken retrieves a stored token
func (r *Registry) GetToken(name string) (string, error) {
	return r.getToken(name)
}

func (r *Registry) getToken(name string) (string, error) {
	var token string
	err := r.db.QueryRow("SELECT token FROM connector_tokens WHERE name = ?", name).Scan(&token)
	return token, err
}

// DeleteToken removes a connector's token (disconnect)
func (r *Registry) DeleteToken(name string) error {
	_, err := r.db.Exec("DELETE FROM connector_tokens WHERE name = ?", name)
	return err
}

// OAuthConfig returns the OAuth configuration for a connector
type OAuthConfig struct {
	Name         string
	AuthURL      string
	TokenURL     string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
}

func (r *Registry) OAuthConfig(name string) (*OAuthConfig, error) {
	c, ok := r.connectors[name]
	if !ok {
		return nil, fmt.Errorf("connector not found: %s", name)
	}
	return &OAuthConfig{
		Name:         c.Name,
		AuthURL:      c.AuthURL,
		TokenURL:     c.TokenURL,
		ClientID:     c.ClientID,
		ClientSecret: c.ClientSecret,
		Scopes:       c.Scopes,
	}, nil
}

// RegisterTools adds all connected connectors' tools to the agent's tool registry
func (r *Registry) RegisterTools(toolReg *tools.Registry) {
	for _, c := range r.connectors {
		token, err := r.getToken(c.Name)
		if err != nil || token == "" {
			continue
		}
		for _, t := range c.Tools {
			toolReg.Register(t)
		}
	}
}
