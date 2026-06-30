package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/job-match/backend/internal/config"
)

type KeycloakClient struct {
	cfg        config.KeycloakConfig
	httpClient *http.Client
}

type CreateUserRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	Enabled   bool   `json:"enabled"`
	Credentials []KeycloakCredential `json:"credentials"`
}

type KeycloakCredential struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Temporary bool   `json:"temporary"`
}

func NewKeycloak(cfg config.KeycloakConfig) *KeycloakClient {
	return &KeycloakClient{
		cfg:        cfg,
		httpClient: &http.Client{},
	}
}

func (k *KeycloakClient) getAdminToken(ctx context.Context) (string, error) {
	tokenURL := fmt.Sprintf("%s/realms/master/protocol/openid-connect/token", k.cfg.BaseURL)

	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", "admin-cli")
	data.Set("username", k.cfg.AdminUser)
	data.Set("password", k.cfg.AdminPassword)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	token, ok := result["access_token"].(string)
	if !ok {
		return "", fmt.Errorf("keycloak: no access_token in response")
	}
	return token, nil
}

// CreateUser cria o usuário no Keycloak e retorna o ID gerado.
func (k *KeycloakClient) CreateUser(ctx context.Context, req CreateUserRequest) (string, error) {
	token, err := k.getAdminToken(ctx)
	if err != nil {
		return "", fmt.Errorf("keycloak admin token: %w", err)
	}

	usersURL := fmt.Sprintf("%s/admin/realms/%s/users", k.cfg.BaseURL, k.cfg.Realm)
	body, _ := json.Marshal(req)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, usersURL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+token)

	resp, err := k.httpClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("keycloak create user: status %d", resp.StatusCode)
	}

	// O Keycloak retorna o ID no header Location: .../users/{id}
	location := resp.Header.Get("Location")
	parts := strings.Split(location, "/")
	return parts[len(parts)-1], nil
}

// DeleteUser remove um usuário do Keycloak (rollback de compensação).
func (k *KeycloakClient) DeleteUser(ctx context.Context, keycloakID string) error {
	token, err := k.getAdminToken(ctx)
	if err != nil {
		return err
	}

	deleteURL := fmt.Sprintf("%s/admin/realms/%s/users/%s", k.cfg.BaseURL, k.cfg.Realm, keycloakID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}
