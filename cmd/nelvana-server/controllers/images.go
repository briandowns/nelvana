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

func (c *Controller) imageHandlerGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		imageName := mux.Vars(r)["name"]
		if imageName == "" {
			c.log.Error("failed to get image", zap.Error(errors.New("empty image handler provided")))
			return
		}

		image, err := c.db.ImageByName(imageName)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(image); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) imageHandlerPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var image database.Image
		if err := json.NewDecoder(r.Body).Decode(&image); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.NewImage(&image); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(image); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) imageHandlerDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		if id == "" {
			c.log.Error("failed to get image", zap.Error(errors.New("empty image param provided")))
			return
		}

		imageID, err := strconv.Atoi(id)
		if err != nil {
			c.log.Error(err.Error())
			return
		}

		image, err := c.db.ImageByID(imageID)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.ImageDelete(int(image.ID)); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		_, _ = fmt.Fprintf(w, "%d", http.StatusOK)
	}
}

func (c *Controller) imageHandlerPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		imageName := mux.Vars(r)["name"]
		if imageName == "" {
			c.log.Error("failed to get image", zap.Error(errors.New("empty image handler provided")))
			return
		}

		var rar database.Image
		if err := json.NewDecoder(r.Body).Decode(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.ImageUpdate(imageName, &rar); err != nil {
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

// imagesHandler
func (c *Controller) imagesHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		images, err := c.db.Images()
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(images); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}
