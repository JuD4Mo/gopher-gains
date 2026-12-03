package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JuD4Mo/gopher-gains/internal/config"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

type fakeResolver struct{}

func (fakeResolver) ResolveUser(context.Context, Claims) (int, error) { return 7, nil }

func TestAuthenticate(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	cfg := config.AuthConfig{Issuer: "http://issuer", Audience: "api"}
	m := newMiddleware(cfg, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{key.Public()}}, fakeResolver{})

	sign := func(k *rsa.PrivateKey, change func(map[string]any)) string {
		claims := map[string]any{
			"iss": "http://issuer", "aud": "api", "sub": "abc",
			"iat": time.Now().Unix(), "exp": time.Now().Add(time.Minute).Unix(),
		}
		change(claims)
		signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: k}, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := jwt.Signed(signer).Claims(claims).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + raw
	}
	same := func(map[string]any) {}
	roles := func(c map[string]any) { c["realm_access"] = map[string]any{"roles": []string{"admin"}} }

	cases := []struct {
		name   string
		header string
		status int
		admin  bool
	}{
		{"valid member", sign(key, same), 200, false},
		{"valid admin", sign(key, roles), 200, true},
		{"missing", "", 401, false},
		{"garbage", "Bearer nope", 401, false},
		{"wrong key", sign(other, same), 401, false},
		{"expired", sign(key, func(c map[string]any) { c["exp"] = time.Now().Add(-time.Hour).Unix() }), 401, false},
		{"wrong audience", sign(key, func(c map[string]any) { c["aud"] = "web" }), 401, false},
		{"wrong issuer", sign(key, func(c map[string]any) { c["iss"] = "http://evil" }), 401, false},
		{"no subject", sign(key, func(c map[string]any) { delete(c, "sub") }), 401, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got Principal
			h := m.Authenticate(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = From(r.Context()) }))
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set("Authorization", tc.header)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if tc.status == 200 && (got.UserID != 7 || got.Admin != tc.admin) {
				t.Fatalf("principal %+v", got)
			}
		})
	}
}

func TestPrincipal(t *testing.T) {
	nobody := From(context.Background())
	if nobody.CanAccess(0) || nobody.ScopeUser(0) != -1 {
		t.Fatal("a missing principal must not access anything")
	}
	member := Principal{UserID: 7}
	if member.ScopeUser(9) != 7 || member.TargetUser(9) != 7 || member.CanAccess(9) || !member.CanAccess(7) {
		t.Fatal("a member must be limited to themselves")
	}
	admin := Principal{UserID: 1, Admin: true}
	if admin.ScopeUser(0) != 0 || admin.ScopeUser(9) != 9 || admin.TargetUser(0) != 1 || admin.TargetUser(9) != 9 || !admin.CanAccess(9) {
		t.Fatal("an admin can act for others")
	}
}
