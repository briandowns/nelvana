package controllers

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/ssh"

	"github.com/briandowns/nelvana/database"
)

//go:embed static
var staticFS embed.FS

const (
	webPath     = "/web"
	sessionName = "nelvana"
)

// images listed here can be selected
var allowedImages = []string{
	"docker.io/alpine:3.24.2",
	"docker.io/briandowns/freebsd-dev:15.1",
	"ghcr.io/freebsd/freebsd-runtime:14.3",
	"ghcr.io/freebsd/freebsd-dynamic:14.3",
	"ghcr.io/freebsd/freebsd-dynamic:14.4",
	"ghcr.io/freebsd/freebsd-runtime:14.4",
	"ghcr.io/freebsd/freebsd-notoolchain:15.1",
	"ghcr.io/freebsd/freebsd-toolchain:15.1",
	"ghcr.io/freebsd/freebsd-runtime:15.1",
	"ghcr.io/freebsd/freebsd-dynamic:15.1",
}

var (
	usernameRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,31}$`)
	nameRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,62}$`)
)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("x"), bcrypt.DefaultCost)

type web struct {
	c     *Controller
	store *sessions.CookieStore
}

// addWebHandlers serves the single page app and its JSON API.
func (c *Controller) addWebHandlers(router *mux.Router) error {
	// hash + encryption keys. Random per start, so sessions reset on
	// restart. Load these from config if you want them to survive.
	secret := make([]byte, 64)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	store := sessions.NewCookieStore(secret[:32], secret[32:])
	store.MaxAge(7 * 24 * 3600)

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		return err
	}

	wb := &web{
		c:     c,
		store: store,
	}
	logged := WithLogging(c.log)

	router.HandleFunc(frontendPath, logged(func(w http.ResponseWriter, r *http.Request) {
		pageHeaders(w)
		http.ServeFileFS(w, r, sub, "index.html")
	})).Methods(http.MethodGet)

	files := http.StripPrefix("/static/", http.FileServerFS(sub))
	router.PathPrefix("/static/").Handler(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			pageHeaders(w)
			files.ServeHTTP(w, r)
		})).Methods(http.MethodGet)

	// The JSON API used by app.js.
	api := func(h http.HandlerFunc) http.HandlerFunc {
		return logged(wb.guard(h))
	}
	router.HandleFunc(webPath+"/login", api(wb.login)).Methods(http.MethodPost)
	router.HandleFunc(webPath+"/register", api(wb.register)).Methods(http.MethodPost)
	router.HandleFunc(webPath+"/logout", api(wb.logout)).Methods(http.MethodPost)
	router.HandleFunc(webPath+"/me", api(wb.auth(wb.me))).Methods(http.MethodGet)
	router.HandleFunc(webPath+"/dashboard", api(wb.auth(wb.dashboard))).Methods(http.MethodGet)
	router.HandleFunc(webPath+"/keys", api(wb.auth(wb.addKey))).Methods(http.MethodPost)
	router.HandleFunc(webPath+"/containers", api(wb.auth(wb.addContainer))).Methods(http.MethodPost)
	router.HandleFunc(webPath+"/containers/{id}", api(wb.auth(wb.delContainer))).Methods(http.MethodDelete)

	return nil
}

// ---- helpers --------------------------------------------------------------

func pageHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; "+
		"style-src 'self'; connect-src 'self'; base-uri 'none'; "+
		"form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cache-Control", "no-cache")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request")
		return false
	}
	return true
}

// guard blocks cross-site requests: browsers can't add a custom header to a
// cross-site request without a CORS preflight (which this server never
// allows), so requiring one on every state-changing call is enough.
func (wb *web) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet &&
			r.Header.Get("X-Requested-With") != "nelvana" {
			writeErr(w, http.StatusForbidden, "forbidden")
			return
		}
		next(w, r)
	}
}

func (wb *web) sess(r *http.Request) *sessions.Session {
	s, _ := wb.store.Get(r, sessionName) // fresh session if cookie is bad
	return s
}

func (wb *web) save(w http.ResponseWriter, r *http.Request, s *sessions.Session) {
	s.Options.Path = "/"
	s.Options.HttpOnly = true
	s.Options.SameSite = http.SameSiteStrictMode
	s.Options.Secure = r.TLS != nil // behind a TLS proxy: set true

	if err := s.Save(r, w); err != nil {
		wb.c.log.Error(err.Error())
	}
}

type authed func(http.ResponseWriter, *http.Request, *database.User)

func (wb *web) auth(next authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, _ := wb.sess(r).Values["uid"].(uint)
		if uid == 0 {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}

		user, err := wb.c.db.UserByID(uid)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "not logged in")
			return
		}

		next(w, r, user)
	}
}

// startSession logs the user in and replies with their username.
func (wb *web) startSession(w http.ResponseWriter, r *http.Request, status int, user *database.User) {
	s := wb.sess(r)
	s.Values = map[any]any{"uid": user.ID}
	wb.save(w, r, s)
	writeJSON(w, status, map[string]string{"username": user.Username})
}

// ---- login / register / logout --------------------------------------------

// login checks the username and password, and starts a session if valid.
func (wb *web) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	username := strings.ToLower(strings.TrimSpace(in.Username))

	user, err := wb.c.db.UserByUsername(username)
	hash := dummyHash
	if err == nil {
		hash = []byte(user.PasswordHash)
	}
	cmpErr := bcrypt.CompareHashAndPassword(hash, []byte(in.Password))

	if err != nil || cmpErr != nil {
		writeErr(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	wb.startSession(w, r, http.StatusOK, user)
}

// register creates a new user account and starts a session.
func (wb *web) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username  string `json:"username"`
		Email     string `json:"email"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Password  string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	username := strings.ToLower(strings.TrimSpace(in.Username))
	email := strings.TrimSpace(in.Email)

	switch {
	case !usernameRe.MatchString(username):
		writeErr(w, http.StatusBadRequest, "username: 3-32 chars, lowercase letters, digits, - or _, starting with a letter")
		return
	case email != "" && !strings.Contains(email, "@"):
		writeErr(w, http.StatusBadRequest, "email looks invalid")
		return
	case len(in.Password) < 10 || len(in.Password) > 72:
		writeErr(w, http.StatusBadRequest, "password must be 10-72 characters")
		return
	}

	u, err := wb.c.db.UserByUsername(username)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	if u.ID != 0 {
		writeErr(w, http.StatusConflict, "username already taken")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "could not create account")
		return
	}

	user := &database.User{
		Username:     username,
		Email:        email,
		FirstName:    strings.TrimSpace(in.FirstName),
		LastName:     strings.TrimSpace(in.LastName),
		PasswordHash: string(hash),
	}
	if err := wb.c.db.NewUser(user); err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusInternalServerError, "could not create account")
		return
	}

	wb.startSession(w, r, http.StatusCreated, user)
}

// logout ends the session and clears the cookie.
func (wb *web) logout(w http.ResponseWriter, r *http.Request) {
	s := wb.sess(r)
	s.Options.MaxAge = -1
	s.Values = map[any]any{}
	wb.save(w, r, s)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// me returns the current logged-in user's username.
func (wb *web) me(w http.ResponseWriter, r *http.Request, user *database.User) {
	writeJSON(w, http.StatusOK, map[string]string{"username": user.Username})
}

// ---- dashboard ------------------------------------------------------------

type keyJSON struct {
	ID          uint   `json:"id"`
	Fingerprint string `json:"fingerprint"`
}

type containerJSON struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	Fingerprint string `json:"fingerprint"`
	LastStarted string `json:"last_started"`
	Active      bool   `json:"active"`
}

// dashboard returns the user's containers, SSH keys, and allowed images.
func (wb *web) dashboard(w http.ResponseWriter, r *http.Request, user *database.User) {
	keys, err := wb.c.db.SSHKeysByUserID(user.ID)
	if err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusInternalServerError, "internal server error")
		return
	}

	images, err := wb.c.db.Images()
	if err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusInternalServerError, "internal server error")
		return
	}
	_ = images

	cs, err := wb.c.db.ContainersByUserID(user.ID)
	if err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusInternalServerError, "internal server error")
		return
	}

	used := make(map[uint]bool)
	containers := make([]containerJSON, 0, len(cs))

	for _, c := range cs {
		cj := containerJSON{
			ID:    c.ID,
			Name:  c.Name,
			Image: c.Image.Name,
		}
		if c.SSHKeyID != 0 {
			used[c.SSHKeyID] = true
		}

		if c.SSHKey != nil {
			cj.Fingerprint = c.SSHKey.Fingerprint
		}

		if !c.LastStartedAt.IsZero() {
			cj.LastStarted = c.LastStartedAt.Format("2006-01-02 15:04")
			cj.Active = !c.LastStoppedAt.IsZero() || c.LastStartedAt.After(c.LastStoppedAt)
		}
		containers = append(containers, cj)
	}

	allKeys := make([]keyJSON, 0, len(keys))
	freeKeys := make([]keyJSON, 0, len(keys))

	for _, k := range keys {
		kj := keyJSON{
			ID:          k.ID,
			Fingerprint: k.Fingerprint,
		}
		allKeys = append(allKeys, kj)

		if !used[k.ID] {
			freeKeys = append(freeKeys, kj)
		}
	}

	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"containers": containers,
		"keys":       allKeys,
		"free_keys":  freeKeys,
		"images":     allowedImages,
		"host":       host,
	})
}

// ---- keys -----------------------------------------------------------------

// parsePublicKey validates a key and returns it normalized plus its
// SHA256 fingerprint (the same form sshd gives AuthorizedKeysCommand %f).
// Re-marshaling drops any authorized_keys options (command=, etc.) and the
// comment, so only a bare "type base64" line is ever stored.
func parsePublicKey(text string) (line, fp string, err error) {
	pub, _, _, rest, err := ssh.ParseAuthorizedKey(
		[]byte(strings.TrimSpace(text)))
	if err != nil {
		return "", "", errors.New("not a valid SSH public key")
	}

	if len(bytes.TrimSpace(rest)) != 0 {
		return "", "", errors.New("provide exactly one key")
	}

	if pub.Type() == "ssh-dss" {
		return "", "", errors.New("DSA keys are not supported")
	}

	line = strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))

	return line, ssh.FingerprintSHA256(pub), nil
}

func (wb *web) addKey(w http.ResponseWriter, r *http.Request, user *database.User) {
	var in struct {
		PublicKey string `json:"public_key"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	line, fp, err := parsePublicKey(in.PublicKey)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	key := &database.SSHKey{
		UserID:      user.ID,
		PublicKey:   line,
		Fingerprint: fp,
	}
	if err := wb.c.db.NewSSHKey(key); err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusConflict, "could not add key (already registered?)")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"fingerprint": fp})
}

// ---- containers -----------------------------------------------------------

// addContainer creates a new container for the user, associated with a specific SSH key and image.
func (wb *web) addContainer(w http.ResponseWriter, r *http.Request, user *database.User) {
	var in struct {
		KeyID uint   `json:"key_id"`
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	if !readJSON(w, r, &in) {
		return
	}

	name := strings.ToLower(strings.TrimSpace(in.Name))

	if !nameRe.MatchString(name) {
		writeErr(w, http.StatusBadRequest, "name: lowercase letters, digits, . _ - (max 63)")
		return
	}

	var allowed bool
	for _, img := range allowedImages {
		if img == in.Image {
			allowed = true
		}
	}
	if !allowed {
		writeErr(w, http.StatusBadRequest, "choose an image from the list")
		return
	}

	key, err := wb.c.db.SSHKeyByID(in.KeyID)
	if err != nil || key.UserID != user.ID { // ownership check
		writeErr(w, http.StatusBadRequest, "unknown key")
		return
	}

	kid := key.ID
	c := &database.Container{
		SSHKeyID:   kid,
		Name:       name,
		ImageID:    1,
		Persistent: false,
	}
	if err := wb.c.db.NewContainer(c); err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusConflict, "that key already has a container")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]uint{"id": c.ID})
}

func (wb *web) delContainer(w http.ResponseWriter, r *http.Request, user *database.User) {
	id, err := strconv.ParseUint(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}

	if err := wb.c.db.ContainerDelete(uint(id)); err != nil {
		wb.c.log.Error(err.Error())
		writeErr(w, http.StatusNotFound, "could not delete container")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
