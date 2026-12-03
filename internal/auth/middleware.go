package auth

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/config"
	"github.com/JuD4Mo/gopher-gains/internal/errs"
	"github.com/JuD4Mo/gopher-gains/internal/response"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/rs/zerolog"
)

const adminRole = "admin"

// Claims is what the API needs from a Keycloak access token.
type Claims struct {
	Subject       string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	RealmAccess   struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	IssuedAt time.Time `json:"-"`
}

// Resolver finds the local user of a token, creating it on the first visit.
type Resolver interface {
	ResolveUser(ctx context.Context, claims Claims) (int, error)
}

type Middleware struct {
	verifier *oidc.IDTokenVerifier
	resolver Resolver
}

func NewMiddleware(cfg config.AuthConfig, resolver Resolver) *Middleware {
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 5 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, cfg.JWKSURL)
	return newMiddleware(cfg, keys, resolver)
}

func newMiddleware(cfg config.AuthConfig, keys oidc.KeySet, resolver Resolver) *Middleware {
	return &Middleware{
		// Checks signature, issuer, audience and expiry.
		verifier: oidc.NewVerifier(cfg.Issuer, keys, &oidc.Config{
			ClientID:             cfg.Audience,
			SupportedSigningAlgs: []string{oidc.RS256},
		}),
		resolver: resolver,
	}
}

// Authenticate rejects requests without a valid token.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, raw, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") || raw == "" {
			response.Error(w, errs.NewUnauthorizedError("sign in to continue", true))
			return
		}

		token, err := m.verifier.Verify(r.Context(), raw)
		if err != nil {
			zerolog.Ctx(r.Context()).Warn().Err(err).Msg("token rejected")
			response.Error(w, errs.NewUnauthorizedError("your session is not valid, sign in again", true))
			return
		}

		var claims Claims
		if err := token.Claims(&claims); err != nil || claims.Subject == "" {
			response.Error(w, errs.NewUnauthorizedError("your session is not valid, sign in again", true))
			return
		}
		claims.IssuedAt = token.IssuedAt

		userID, err := m.resolver.ResolveUser(r.Context(), claims)
		if err != nil {
			response.Error(w, err)
			return
		}

		ctx := WithPrincipal(r.Context(), Principal{
			UserID: userID,
			Admin:  slices.Contains(claims.RealmAccess.Roles, adminRole),
		})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAdmin must run after Authenticate.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !From(r.Context()).Admin {
			response.Error(w, ErrForbidden())
			return
		}
		next.ServeHTTP(w, r)
	})
}
