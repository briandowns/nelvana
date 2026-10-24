package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
	"go.uber.org/zap"
)

// Middleware provides a convenient mechanism for filtering HTTP requests
// entering the application. It returns a new handler which performs various
// operations and finishes with calling the next HTTP handler.
type Middleware func(http.HandlerFunc) http.HandlerFunc

// ChainMiddleware provides syntactic sugar to create a new middleware
// which will be the result of chaining the ones received as parameters.
func ChainMiddleware(mw ...Middleware) Middleware {
	return func(final http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			last := final
			for i := len(mw) - 1; i >= 0; i-- {
				last = mw[i](last)
			}
			last(w, r)
		}
	}
}

// Authenticator defines the behavior of authentication. This is
// primarily to allow our API's to be flexible with authentication.
type Authenticator interface {
	Authenticate(handler http.HandlerFunc) http.HandlerFunc
}

// Authorizer defines the behavior of authorization.
type Authorizer interface {
	Authorize(handler http.HandlerFunc) http.HandlerFunc
}

// TokenAuth contains the auth token.
type TokenAuth struct {
	conf            *config.Config
	db              *database.DB
	AuthHeaderField string
}

const defaultAuthHeaderField = "X-Nelvana-Token"

// Authenticate adds a token authentication wrapper to an HTTP handler
func (t *TokenAuth) Authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := t.authenticateWithTokenAuth(r); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}

// authenticateWithTokenAuth compares the given token with the request token.
func (t *TokenAuth) authenticateWithTokenAuth(r *http.Request) error {
	token := r.Header.Get(defaultAuthHeaderField)
	fmt.Println("XXX - Token:", token)

	if token == "" {
		return errors.New("invalid authorization header")
	}

	user, err := t.db.UserByToken(token)
	if err != nil {
		return err
	}
	fmt.Printf("XXX - User: %+v\n", user)

	if user.ID == 0 || user.Token != token {
		return errors.New("invalid credentials")
	}

	return nil
}

// RBAC contains the roles and permissions for role-based access control.
type RBAC struct {
	conf  *config.Config
	db    *database.DB
	roles RolesDefinition
}

// Authorize adds a role-based access control wrapper to an HTTP handler.
func (r *RBAC) Authorize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if err := r.authorize(req); err != nil {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("forbidden operation: " + strings.ToLower(req.Method)))
			return
		}

		next.ServeHTTP(w, req)
	}
}

// authorize
func (r *RBAC) authorize(req *http.Request) error {
	token := req.Header.Get(defaultAuthHeaderField)

	if token == "" {
		return errors.New("invalid authorization header")
	}

	user, err := r.db.UserByToken(token)
	if err != nil {
		return errors.New("invalid credentials")
	}

	if !r.roles.Contains(user.Role.Name) {
		return errors.New("user not authorized")
	}

	return nil
}

// statusWriter holds the underlying ResponseWriter, the status,
// and the length of the response for use in logging
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WithLogging provides a middleware that logs the initial request
// and response details.
func WithLogging(logger *zap.Logger) Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now().UTC()
			sw := statusWriter{
				ResponseWriter: w,
			}
			defer func() {
				logger.With(
					zap.String("host", r.Host),
					zap.String("remote-addr", r.RemoteAddr),
					zap.String("method", r.Method),
					zap.String("request-uri", r.RequestURI),
					zap.String("proto", r.Proto),
					zap.Int("status", sw.status),
					zap.String("user-agent", r.UserAgent()),
					zap.Int64("duration", time.Since(start).Nanoseconds()),
				).Info("request/response")
			}()
			next.ServeHTTP(&sw, r)
		}
	}
}
