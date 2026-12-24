package handler

import (
	"competition-aggregation/api/internal/httputil"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	httputil.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
