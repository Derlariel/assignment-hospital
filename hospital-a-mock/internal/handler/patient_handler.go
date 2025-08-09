package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"agnos-middleware/hospital-a-mock/internal/mock"

	"github.com/gorilla/mux"
)

func SearchPatientByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	patients := mock.GetPatients()

	for _, p := range patients {
		if strings.EqualFold(p["hn"].(string), id) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{
		"error": "patient not found",
	})
}
