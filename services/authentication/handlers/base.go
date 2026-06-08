package handlers

import "net/http"

type BaseHandler struct{}

func (h *BaseHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
