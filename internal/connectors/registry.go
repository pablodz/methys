package connectors

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sort"
)

type Connector struct {
	Name         string
	Description  string
	Icon         string
	Category     string
	AuthURL      string
	TokenURL     string
	ClientID     string
	ClientSecret string
	Scopes       []string
	HealthCheck  func(ctx context.Context, token string) (bool, error)
	PromptHint   string
}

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

type ConnectorStatus struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Category    string `json:"category"`
	Connected   bool   `json:"connected"`
	Healthy     bool   `json:"healthy"`
}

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
			Category:    c.Category,
			Connected:   connected,
			Healthy:     healthy,
		})
	}
	sort.Slice(statuses, func(i, j int) bool { return statuses[i].Name < statuses[j].Name })
	return statuses
}

func (r *Registry) StoreToken(name, token string) error {
	_, err := r.db.Exec(
		"INSERT INTO connector_tokens (name, token, created_at) VALUES (?, ?, datetime('now')) ON CONFLICT(name) DO UPDATE SET token = ?, updated_at = datetime('now')",
		name, token, token,
	)
	return err
}

func (r *Registry) GetToken(name string) (string, error) {
	return r.getToken(name)
}

func (r *Registry) getToken(name string) (string, error) {
	var token string
	err := r.db.QueryRow("SELECT token FROM connector_tokens WHERE name = ?", name).Scan(&token)
	return token, err
}

func (r *Registry) DeleteToken(name string) error {
	_, err := r.db.Exec("DELETE FROM connector_tokens WHERE name = ?", name)
	return err
}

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
