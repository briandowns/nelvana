package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/briandowns/nelvana/database"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

var errkeyAlreadyExists = errors.New("key already exists")

func (c *Controller) keyHandlerPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var nkr database.SSHKey
		if err := json.NewDecoder(r.Body).Decode(&nkr); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		username := mux.Vars(r)["username"]
		if username == "" {
			c.log.Error("failed to get key", zap.Error(errors.New("empty username provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		// make sure that key does not already exist
		key, err := c.db.SSHKeyByUsername(username)
		if err != nil {
			if !errors.Is(err, database.ErrRecordNotFound) {
				c.log.Error(err.Error())
				http.Error(w, "", http.StatusInternalServerError)
				return
			}
		}

		if key == nil {
			c.log.Error(errUserAlreadyExists.Error())
			http.Error(w, errUserAlreadyExists.Error(), http.StatusConflict)
			return
		}

		newSSHKey := database.SSHKey{
			PublicKey:   nkr.PublicKey,
			Fingerprint: nkr.Fingerprint,
			UserID:      key.UserID,
		}

		if err := c.db.NewSSHKey(&newSSHKey); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(newSSHKey); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) keyHandlerGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		if id == "" {
			c.log.Error("failed to get key", zap.Error(errors.New("empty id provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		val64, err := strconv.ParseUint(id, 10, 64)
		if err != nil {
			c.log.Error("failed to convert string id")
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		sshKeyID := uint(val64)

		key, err := c.db.SSHKeyByID(sshKeyID)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(key); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) keyHandlerDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := mux.Vars(r)["username"]
		if username == "" {
			c.log.Error("failed to get key", zap.Error(errors.New("empty username provided")))
			http.Error(w, "", http.StatusBadRequest)
			return
		}

		key, err := c.db.SSHKeyByUsername(username)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		if key == nil {
			c.log.Info("key not found", zap.String("username", username))
			http.Error(w, "key not found", http.StatusBadRequest)
			return
		}

		if err := c.db.SSHKeyDelete(key.ID); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		_, _ = fmt.Fprintf(w, "%d", http.StatusOK)
	}
}

func (c *Controller) keyHandlerPatch() http.HandlerFunc {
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
