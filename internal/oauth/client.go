package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *Store) CreateClientRecord(ctx context.Context, userID int64, name string, redirectURIs []string) (string, *Client, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return "", nil, ErrInvalidClientName
	}
	applicationType, err := ValidateRedirectURIs(redirectURIs)
	if err != nil {
		return "", nil, err
	}
	id, err := randomToken("ito_client_", 18)
	if err != nil {
		return "", nil, err
	}
	secret, err := randomToken("ito_secret_", 32)
	if err != nil {
		return "", nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), 10)
	if err != nil {
		return "", nil, err
	}
	client := &Client{
		ID:              id,
		UserID:          userID,
		Name:            name,
		SecretHash:      string(hash),
		RedirectURIs:    append([]string(nil), redirectURIs...),
		ApplicationType: applicationType,
		CreatedAt:       formatTime(s.nowUTC()),
	}
	if err := s.CreateClient(ctx, client); err != nil {
		return "", nil, err
	}
	return secret, client, nil
}

func (s *Store) ClientRecord(ctx context.Context, id string) (*Client, error) {
	return s.getClient(ctx, id)
}

func (s *Store) ClientRedirectsJSON(client *Client) (string, error) {
	if client == nil {
		return "", errors.New("oauth client is required")
	}
	value, err := json.Marshal(client.RedirectURIs)
	return string(value), err
}
