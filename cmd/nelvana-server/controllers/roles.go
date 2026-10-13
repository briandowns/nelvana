package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/briandowns/nelvana/database"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

func (c *Controller) roleHandlerGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleName := mux.Vars(r)["name"]
		if roleName == "" {
			c.log.Error("failed to get role", zap.Error(errors.New("empty role handler provided")))
			return
		}

		role, err := c.db.RoleByName(roleName)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(role); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) roleHandlerPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rar database.Role
		if err := json.NewDecoder(r.Body).Decode(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.NewRole(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) roleHandlerDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleName := mux.Vars(r)["name"]
		if roleName == "" {
			c.log.Error("failed to get role", zap.Error(errors.New("empty role handler provided")))
			return
		}

		role, err := c.db.RoleByName(roleName)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.RoleDelete(int(role.ID)); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		fmt.Fprintf(w, "%d", http.StatusOK)
	}
}

func (c *Controller) roleHandlerPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roleName := mux.Vars(r)["name"]
		if roleName == "" {
			c.log.Error("failed to get role", zap.Error(errors.New("empty role handler provided")))
			return
		}

		var rar database.Role
		if err := json.NewDecoder(r.Body).Decode(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.RoleUpdate(roleName, &rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

// rolesHandler
func (c *Controller) rolesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roles, err := c.db.Roles()
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(roles); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}
