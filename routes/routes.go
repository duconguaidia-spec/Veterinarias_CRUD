package routes

import (
	"API_GO_CRUD/controllers"
	"github.com/gorilla/mux"
)

func RegisterAllRoutes(r *mux.Router) {
r.HandleFunc("/especialidades", controllers.GetAllEspecialidades).Methods("GET")
	r.HandleFunc("/especialidades/{id}", controllers.GetEspecialidadByID).Methods("GET")
	r.HandleFunc("/especialidades", controllers.CreateEspecialidad).Methods("POST")
	r.HandleFunc("/especialidades/{id}", controllers.UpdateEspecialidad).Methods("PUT")
	r.HandleFunc("/especialidades/{id}", controllers.DeleteEspecialidad).Methods("DELETE")
}