package handler

import (
	"net/http"

	"github.com/xeuxdev/go-blog-api/database"
	"github.com/xeuxdev/go-blog-api/utils"
)

type HealthData struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

func Health(w http.ResponseWriter, r *http.Request) {

	dbStatus := "ok"
	if database.DB == nil || database.DB.Ping(r.Context()) != nil {
		dbStatus = "down"
	}

	data := HealthData{
		Service: "blog-api",
		Status: func() string {
			if dbStatus == "ok" {
				return "services are running"
			}
			return "down"
		}(),
	}

	utils.RespondSuccess(w, http.StatusOK, "Health check passed", data)
}
