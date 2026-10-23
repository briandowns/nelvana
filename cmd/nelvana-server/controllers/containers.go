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

func (c *Controller) containerHandlerGet() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		containerName := mux.Vars(r)["name"]
		if containerName == "" {
			c.log.Error("failed to get container", zap.Error(errors.New("empty container handler provided")))
			return
		}

		container, err := c.db.ContainerByName(containerName)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(container); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) containerHandlerPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rar database.Container
		if err := json.NewDecoder(r.Body).Decode(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.NewContainer(&rar); err != nil {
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

func (c *Controller) containerHandlerDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		containerName := mux.Vars(r)["name"]
		if containerName == "" {
			c.log.Error("failed to get container", zap.Error(errors.New("empty container handler provided")))
			return
		}

		container, err := c.db.ContainerByName(containerName)
		if err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if err := c.db.ContainerDelete(container.ID); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		if _, err := fmt.Fprintf(w, "%d", http.StatusOK); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

func (c *Controller) containerHandlerPatch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		containerName := mux.Vars(r)["name"]
		if containerName == "" {
			c.log.Error("failed to get container", zap.Error(errors.New("empty container handler provided")))
			return
		}

		var rar database.Container
		if err := json.NewDecoder(r.Body).Decode(&rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}

		// if err := c.db.ContainerUpdate(containerName, &rar); err != nil {
		// 	c.log.Error(err.Error())
		// 	http.Error(w, "", http.StatusInternalServerError)
		// 	return
		// }

		if err := json.NewEncoder(w).Encode(rar); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}

// containersHandler
func (c *Controller) containersHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// containers, err := c.db.Containers()
		// if err != nil {
		// 	c.log.Error(err.Error())
		// 	http.Error(w, "", http.StatusInternalServerError)
		// 	return
		// }

		// ctx := context.Background()

		// cs, err := containers.List(ctx, nil)
		// if err != nil {
		// 	fmt.Println(err)
		// 	os.Exit(1)
		// }

		if err := json.NewEncoder(w).Encode("{}"); err != nil {
			c.log.Error(err.Error())
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
	}
}
