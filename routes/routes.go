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

	r.HandleFunc("/productos-veterinaria", controllers.GetAllProductosVeterinaria).Methods("GET")
	r.HandleFunc("/productos-veterinaria/{id}", controllers.GetProductoVeterinariaByID).Methods("GET")
	r.HandleFunc("/productos-veterinaria", controllers.CreateProductoVeterinaria).Methods("POST")
	r.HandleFunc("/productos-veterinaria/{id}", controllers.UpdateProductoVeterinaria).Methods("PUT")
	r.HandleFunc("/productos-veterinaria/{id}", controllers.DeleteProductoVeterinaria).Methods("DELETE")

}