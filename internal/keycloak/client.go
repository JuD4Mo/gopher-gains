// Package keycloak manages accounts through the Keycloak admin API.
package keycloak

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/config"
)

var (
	ErrConflict    = errors.New("keycloak: account already exists")
	ErrNotFound    = errors.New("keycloak: account not found")
	ErrRejected    = errors.New("keycloak: data rejected")
	ErrUnavailable = errors.New("keycloak: not available")
)

type Client struct {
	cfg  config.AuthConfig
	http *http.Client
}

func NewClient(cfg config.AuthConfig) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: 8 * time.Second}}
}

type Profile struct {
	Email     string
	FirstName string
	LastName  string
}

// CreateUser makes the account. The password must be changed on the first sign in.
func (c *Client) CreateUser(ctx context.Context, p Profile, password string) (string, error) {
	res, err := c.do(ctx, http.MethodPost, "/users", map[string]any{
		"username":    p.Email,
		"email":       p.Email,
		"firstName":   p.FirstName,
		"lastName":    p.LastName,
		"enabled":     true,
		"credentials": []map[string]any{{"type": "password", "value": password, "temporary": true}},
	}, nil)
	if err != nil {
		return "", err
	}
	id := path.Base(res.Header.Get("Location"))
	if id == "." || id == "/" {
		return "", fmt.Errorf("%w: no id for the new account", ErrUnavailable)
	}
	return id, nil
}

// UpdateUser changes the profile. A new email has to be verified again.
func (c *Client) UpdateUser(ctx context.Context, id string, p Profile) error {
	// Keycloak replaces the whole account, so start from the current one.
	account := map[string]any{}
	if _, err := c.do(ctx, http.MethodGet, "/users/"+url.PathEscape(id), nil, &account); err != nil {
		return err
	}
	if current, _ := account["email"].(string); !strings.EqualFold(current, p.Email) {
		account["emailVerified"] = false
	}
	account["username"] = p.Email
	account["email"] = p.Email
	account["firstName"] = p.FirstName
	account["lastName"] = p.LastName
	_, err := c.do(ctx, http.MethodPut, "/users/"+url.PathEscape(id), account, nil)
	return err
}

// SetPassword sets a password that must be changed on the next sign in.
func (c *Client) SetPassword(ctx context.Context, id, password string) error {
	_, err := c.do(ctx, http.MethodPut, "/users/"+url.PathEscape(id)+"/reset-password",
		map[string]any{"type": "password", "value": password, "temporary": true}, nil)
	return err
}

func (c *Client) DeleteUser(ctx context.Context, id string) error {
	_, err := c.do(ctx, http.MethodDelete, "/users/"+url.PathEscape(id), nil, nil)
	return err
}

func (c *Client) token(ctx context.Context) (string, error) {
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {c.cfg.ClientID},
		"client_secret": {c.cfg.ClientSecret},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: token request answered %d", ErrUnavailable, res.StatusCode)
	}

	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return body.AccessToken, nil
}

func (c *Client) do(ctx context.Context, method, endpoint string, in, out any) (*http.Response, error) {
	token, err := c.token(ctx)
	if err != nil {
		return nil, err
	}

	var payload io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.cfg.AdminURL+endpoint, payload)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusConflict:
		return nil, ErrConflict
	case res.StatusCode == http.StatusNotFound:
		return nil, ErrNotFound
	case res.StatusCode == http.StatusBadRequest:
		var body struct {
			ErrorMessage     string `json:"errorMessage"`
			ErrorDescription string `json:"error_description"`
		}
		_ = json.NewDecoder(res.Body).Decode(&body)
		return nil, fmt.Errorf("%w: %s%s", ErrRejected, body.ErrorMessage, body.ErrorDescription)
	case res.StatusCode >= 300:
		return nil, fmt.Errorf("%w: %s %s answered %d", ErrUnavailable, method, endpoint, res.StatusCode)
	}
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrUnavailable, err)
		}
	}
	return res, nil
}
