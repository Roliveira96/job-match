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

// SetEmailVerified atualiza o atributo emailVerified do usuário via API administrativa.
func (k *KeycloakClient) SetEmailVerified(ctx context.Context, keycloakID string, verified bool) error {
	token, err := k.getAdminToken(ctx)
	if err != nil {
		return fmt.Errorf("keycloak admin token: %w", err)
	}

	userURL := fmt.Sprintf("%s/admin/realms/%s/users/%s", k.cfg.BaseURL, k.cfg.Realm, keycloakID)
	body, _ := json.Marshal(map[string]bool{"emailVerified": verified})

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, userURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("keycloak set email verified: status %d", resp.StatusCode)
	}
	return nil
}

// Login autentica o usuário no Keycloak usando o fluxo Resource Owner Password Credentials.
func (k *KeycloakClient) Login(ctx context.Context, username, password string) (string, string, error) {
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", k.cfg.BaseURL, k.cfg.Realm)

	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("client_id", k.cfg.ClientID)
	if k.cfg.ClientSecret != "" {
		data.Set("client_secret", k.cfg.ClientSecret)
	}
	data.Set("username", username)
	data.Set("password", password)
	data.Set("scope", "openid")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResult map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResult)
		detail := "invalid credentials"
		if desc, ok := errResult["error_description"].(string); ok {
			detail = desc
		} else if errName, ok := errResult["error"].(string); ok {
			detail = errName
		}
		return "", "", fmt.Errorf("status %d: %s", resp.StatusCode, detail)
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", err
	}

	accessToken, ok1 := result["access_token"].(string)
	refreshToken, ok2 := result["refresh_token"].(string)
	if !ok1 || !ok2 {
		return "", "", fmt.Errorf("keycloak: missing tokens in response")
	}

	return accessToken, refreshToken, nil
}

// Logout revoga a sessão no Keycloak invalidando o refresh token.
func (k *KeycloakClient) Logout(ctx context.Context, refreshToken string) error {
	logoutURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/logout", k.cfg.BaseURL, k.cfg.Realm)

	data := url.Values{}
	data.Set("client_id", k.cfg.ClientID)
	if k.cfg.ClientSecret != "" {
		data.Set("client_secret", k.cfg.ClientSecret)
	}
	data.Set("refresh_token", refreshToken)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, logoutURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := k.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("keycloak logout: status %d", resp.StatusCode)
	}

	return nil
}

