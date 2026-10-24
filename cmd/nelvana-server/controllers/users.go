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

// userAddReq
type userAddReq struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Status   string `json:"status"`
	Token    string `json:"token"`
}

var (
	errUserAlreadyExists = errors.New("user already exists")
	errKeyAlreadyExists  = errors.New("key already exists")
)

func (c *Controller) userHandlerPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var uar userAddReq
		if err := json.NewDecoder(r.Body).Decode(&uar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if uar.Token == "" {
			c.log.Error("token required in new user request")
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		// make sure that user does not already exist
		user, err := c.db.UserByUsername(uar.Username)
		if err != nil {
			if !errors.Is(err, database.ErrRecordNotFound) {
				c.log.Error(err.Error())
				http.Error(w, "", http.StatusInternalServerError)
				return
			}
		}

		if user.Username != "" {
			c.log.Error(errUserAlreadyExists.Error())
			http.Error(w, errUserAlreadyExists.Error(), http.StatusConflict)
			return
		}

		role, err := c.db.RoleByName(uar.Role)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		newUser := database.User{
			Username: uar.Username,
			RoleID:   uint(role.ID),
		}
		newUser.GenerateToken()

		if err := c.db.NewUser(&newUser); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(newUser); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

// usersHandler
func (c *Controller) usersHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users, err := c.db.Users()
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(users); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) userHandlerGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if username == "" {
			c.log.Error("failed to get user", zap.Error(errors.New("empty username provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		user, err := c.db.UserByUsername(username)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if user == nil || user.ID == 0 {
			c.log.Info("user not found", zap.String("username", username))
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(user); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) userHandlerDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if username == "" {
			c.log.Error("failed to get user", zap.Error(errors.New("empty username provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		user, err := c.db.UserByUsername(username)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		if user == nil {
			c.log.Info("user not found", zap.String("username", username))
			http.Error(w, "user not found", http.StatusBadRequest)
			return
		}

		if err := c.db.UserDelete(int(user.ID)); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		_, _ = fmt.Fprintf(w, "%d", http.StatusOK)
	}
}

func (c *Controller) userHandlerPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if username == "" {
			c.log.Error("failed to get user", zap.Error(errors.New("empty username provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		var uur database.User
		if err := json.NewDecoder(r.Body).Decode(&uur); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		// if err := c.db.UserUpdate(username, &uur); err != nil {
		// 	c.log.Error(err.Error())
		// 	http.Error(w, "", http.StatusInternalServerError)
		// 	return
		// }

		if err := json.NewEncoder(w).Encode(&uur); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}
