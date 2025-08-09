package main

import (
	"agnos-middleware/hospital-a-mock/internal/handler"

	"log"
	"net/http"

	"github.com/gorilla/mux"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func InitDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file:hospital_api?_pragma=foreign_keys(1)&cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database:", err)
	}
	return db
}

func main() {
	r := mux.NewRouter()

	
	r.HandleFunc("/api/v1/patient/search/{id}", handler.SearchPatientByID).Methods("GET")
	port := "9001"
	log.Printf("Mock Hospital A API running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
