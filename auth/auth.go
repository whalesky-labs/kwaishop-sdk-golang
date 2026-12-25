// Package auth implements KwaiShop OAuth grants. The caller owns token storage and rotation.
package auth

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/whalesky-labs/kwaishop-sdk-golang/internal/api"
	"github.com/whalesky-labs/kwaishop-sdk-golang/types"
)

type Service struct{ client *api.Client }

func New(c *api.Client) *Service { return &Service{client: c} }

// AuthorizeURL returns the merchant consent URL for the requested permission scopes.
func (s *Service) AuthorizeURL(redirectURI string, scopes []string, state string) string {
	q := url.Values{
		"response_type": {"code"},
		"app_id":        {s.client.AppKey},
		"scope":         {strings.Join(scopes, ",")},
		"redirect_uri":  {redirectURI},
	}
	if state != "" {
		q.Set("state", state)
	}
	return "https://open.kwaixiaodian.com/oauth/authorize?" + q.Encode()
}

type Scopes []string

func (s *Scopes) UnmarshalJSON(raw []byte) error {
	if len(raw) > 0 && raw[0] == '"' {
		var joined string
		if err := json.Unmarshal(raw, &joined); err != nil {
			return err
		}
		*s = nil
		if joined != "" {
			*s = strings.Split(joined, ",")
		}
		return nil
	}
	return json.Unmarshal(raw, (*[]string)(s))
}

type Token struct {
	types.Response
	AccessToken           string `json:"access_token"`
	TokenType             string `json:"token_type"`
	RefreshToken          string `json:"refresh_token"`
	OpenID                string `json:"open_id"`
	ExpiresIn             int64  `json:"expires_in"`
	RefreshTokenExpiresIn int64  `json:"refresh_token_expires_in"`
	Scopes                Scopes `json:"scopes"`
}

func (s *Service) Exchange(ctx context.Context, code string) (*Token, error) {
	return s.token(ctx, "code", code)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*Token, error) {
	return s.token(ctx, "refresh_token", refreshToken)
}

func (s *Service) ClientCredentials(ctx context.Context) (*Token, error) {
	return s.token(ctx, "client_credentials", "")
}

func (s *Service) token(ctx context.Context, grant, value string) (*Token, error) {
	var token Token
	if err := s.client.Token(ctx, grant, value, &token); err != nil {
		return nil, err
	}
	if token.AccessToken == "" {
		return nil, &api.DecodeError{Field: "access_token"}
	}
	return &token, nil
}
