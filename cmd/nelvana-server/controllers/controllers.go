// Package controllers provides the main controller for the application, responsible for handling HTTP requests and managing the application's state.
package controllers

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/briandowns/nelvana/config"
	"github.com/briandowns/nelvana/database"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const (
	frontendPath = "/"
	healthPath   = "/healthz"

	basePath  = "/api/v1"
	adminPath = basePath + "/admin"

	userPath  = basePath + "/user"
	usersPath = basePath + "/users"

	keyPath  = basePath + "/key"
	keysPath = basePath + "/keys"

	imagePath  = basePath + "/image"
	imagesPath = basePath + "/images"

	containerPath  = basePath + "/container"
	containersPath = basePath + "/containers"

	rolePath  = adminPath + "/role"
	rolesPath = adminPath + "/roles"
)

// Controller is the main controller for the application, responsible for
// handling HTTP requests and managing the application's state.
type Controller struct {
	mu     *sync.Mutex
	log    *zap.Logger
	conf   *config.Config
	db     *database.DB
	semver string
	gitSHA string
}

// Opts contains the options required to create a new Controller instance.
type Opts struct {
	Logger *zap.Logger
	DB     *database.DB
	Conf   *config.Config
	Semver string
	GitSHA string
}

// New creates a new Controller instance and sets up the HTTP router with all the necessary endpoints.
func New(opts *Opts) (*mux.Router, error) {
	c := &Controller{
		mu:     &sync.Mutex{},
		log:    opts.Logger,
		conf:   opts.Conf,
		db:     opts.DB,
		semver: opts.Semver,
		gitSHA: opts.GitSHA,
	}

	return c.addHandlers()
}

// addHandlers builds all endpoints to be passed into the router.
func (c *Controller) addHandlers() (*mux.Router, error) {
	router := mux.NewRouter()

	tokenAuth := TokenAuth{
		conf: c.conf,
		db:   c.db,
	}
	cmAuth := ChainMiddleware(tokenAuth.Authenticate, WithLogging(c.log))

	admin := RBAC{
		conf:  c.conf,
		db:    c.db,
		roles: adminRoles,
	}
	adminAuth := ChainMiddleware(cmAuth, admin.Authorize)

	router.HandleFunc(healthPath, c.healthCheckHandler()).Methods(http.MethodGet)

	router.NotFoundHandler = http.NotFoundHandler()

	// user handlers
	router.HandleFunc(userPath+"/{username}", adminAuth(c.userHandlerGet())).Methods(http.MethodGet)
	router.HandleFunc(userPath+"/{username}", adminAuth(c.userHandlerDelete())).Methods(http.MethodDelete)
	router.HandleFunc(userPath+"/{username}", adminAuth(c.userHandlerPatch())).Methods(http.MethodPatch)
	router.HandleFunc(userPath, adminAuth(c.userHandlerPost())).Methods(http.MethodPost)

	// users handlers
	router.HandleFunc(usersPath, adminAuth(c.usersHandler())).Methods(http.MethodGet)

	// role handlers
	router.HandleFunc(rolePath+"/{name}", adminAuth(c.roleHandlerGet())).Methods(http.MethodGet)
	router.HandleFunc(rolePath+"/{name}", adminAuth(c.roleHandlerDelete())).Methods(http.MethodDelete)
	router.HandleFunc(rolePath+"/{name}", adminAuth(c.roleHandlerPatch())).Methods(http.MethodPatch)
	router.HandleFunc(rolePath, adminAuth(c.roleHandlerPost())).Methods(http.MethodPost)

	// roles handlers
	router.HandleFunc(rolesPath, adminAuth(c.rolesHandler())).Methods(http.MethodGet)

	// image handlers
	router.HandleFunc(imagePath+"/{name}", cmAuth(c.imageHandlerGet())).Methods(http.MethodGet)
	router.HandleFunc(imagePath+"/{name}", cmAuth(c.imageHandlerDelete())).Methods(http.MethodDelete)
	router.HandleFunc(imagePath+"/{name}", cmAuth(c.imageHandlerPatch())).Methods(http.MethodPatch)
	router.HandleFunc(imagePath, cmAuth(c.imageHandlerPost())).Methods(http.MethodPost)

	// images handlers
	router.HandleFunc(imagesPath, cmAuth(c.imagesHandler())).Methods(http.MethodGet)

	// containers handlers
	router.HandleFunc(containerPath+"/{name}", cmAuth(c.containerHandlerGet())).Methods(http.MethodGet)
	router.HandleFunc(containerPath+"/{name}", cmAuth(c.containerHandlerDelete())).Methods(http.MethodDelete)
	router.HandleFunc(containerPath+"/{name}", cmAuth(c.containerHandlerPatch())).Methods(http.MethodPatch)
	router.HandleFunc(containerPath, cmAuth(c.containerHandlerPost())).Methods(http.MethodPost)

	// containers handlers
	router.HandleFunc(containersPath, cmAuth(c.containersHandler())).Methods(http.MethodGet)

	// key handlers
	router.HandleFunc(keyPath+"/{id}", cmAuth(c.keyHandlerGet())).Methods(http.MethodGet)
	router.HandleFunc(keyPath+"/{id}", cmAuth(c.keyHandlerDelete())).Methods(http.MethodDelete)
	router.HandleFunc(keyPath+"/{id}", cmAuth(c.keyHandlerPatch())).Methods(http.MethodPatch)
	router.HandleFunc(keyPath, cmAuth(c.keyHandlerPost())).Methods(http.MethodPost)

	if err := c.addWebHandlers(router); err != nil {
		return nil, err
	}

	return router, nil
}

// healthCheckHandler handles all healthcheck requests.
func (c *Controller) healthCheckHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		versions := map[string]string{
			"version": c.semver,
			"git_sha": c.gitSHA,
		}

		if err := json.NewEncoder(w).Encode(&versions); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}
