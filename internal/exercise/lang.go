package exercise

import (
	"context"
	"net/http"
	"strings"

	"github.com/JuD4Mo/gopher-gains/internal/auth"
)

type langKey struct{}

// WithLang keeps the language the request asked for (Accept-Language), so
// exercises are read in it. Only Spanish has translations; anything else is English.
func WithLang(r *http.Request) context.Context {
	lang := "en"
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Accept-Language"))), "es") {
		lang = "es"
	}
	return context.WithValue(r.Context(), langKey{}, lang)
}

// Lang is WithLang as a middleware.
func Lang(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithLang(r)))
	})
}

// viewer is who is asking, and in which language.
func viewer(ctx context.Context) Viewer {
	p := auth.From(ctx)
	lang, _ := ctx.Value(langKey{}).(string)
	if lang == "" {
		lang = "en"
	}
	return Viewer{UserID: p.UserID, Admin: p.Admin, Lang: lang}
}
