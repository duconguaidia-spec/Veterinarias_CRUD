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

	r.HandleFunc("/resenas-veterinaria", controllers.GetAllResenasVeterinaria).Methods("GET")
	r.HandleFunc("/resenas-veterinaria/{id}", controllers.GetResenaVeterinariaByID).Methods("GET")
	r.HandleFunc("/resenas-veterinaria", controllers.CreateResenaVeterinaria).Methods("POST")
	r.HandleFunc("/resenas-veterinaria/{id}", controllers.UpdateResenaVeterinaria).Methods("PUT")
	r.HandleFunc("/resenas-veterinaria/{id}", controllers.DeleteResenaVeterinaria).Methods("DELETE")

	r.HandleFunc("/servicios-veterinaria", controllers.GetAllServiciosVeterinaria).Methods("GET")
	r.HandleFunc("/servicios-veterinaria/{id}", controllers.GetServicioVeterinariaByID).Methods("GET")
	r.HandleFunc("/servicios-veterinaria", controllers.CreateServicioVeterinaria).Methods("POST")
	r.HandleFunc("/servicios-veterinaria/{id}", controllers.UpdateServicioVeterinaria).Methods("PUT")
	r.HandleFunc("/servicios-veterinaria/{id}", controllers.DeleteServicioVeterinaria).Methods("DELETE")

	r.HandleFunc("/veterinaria-especialidad", controllers.GetAllTrVeterinariaEspecialidad).Methods("GET")
	r.HandleFunc("/veterinaria-especialidad/{id}", controllers.GetTrVeterinariaEspecialidadByID).Methods("GET")
	r.HandleFunc("/veterinaria-especialidad", controllers.CreateTrVeterinariaEspecialidad).Methods("POST")
	r.HandleFunc("/veterinaria-especialidad/{id}", controllers.UpdateTrVeterinariaEspecialidad).Methods("PUT")
	r.HandleFunc("/veterinaria-especialidad/{id}", controllers.DeleteTrVeterinariaEspecialidad).Methods("DELETE")

	r.HandleFunc("/veterinaria-servicio", controllers.GetAllTrVeterinariaServicio).Methods("GET")
	r.HandleFunc("/veterinaria-servicio/{id}", controllers.GetTrVeterinariaServicioByID).Methods("GET")
	r.HandleFunc("/veterinaria-servicio", controllers.CreateTrVeterinariaServicio).Methods("POST")
	r.HandleFunc("/veterinaria-servicio/{id}", controllers.UpdateTrVeterinariaServicio).Methods("PUT")
	r.HandleFunc("/veterinaria-servicio/{id}", controllers.DeleteTrVeterinariaServicio).Methods("DELETE")

	r.HandleFunc("/veterinarias", controllers.GetAllVeterinarias).Methods("GET")
	r.HandleFunc("/veterinarias/{id}", controllers.GetVeterinariaByID).Methods("GET")
	r.HandleFunc("/veterinarias", controllers.CreateVeterinaria).Methods("POST")
	r.HandleFunc("/veterinarias/{id}", controllers.UpdateVeterinaria).Methods("PUT")
	r.HandleFunc("/veterinarias/{id}", controllers.DeleteVeterinaria).Methods("DELETE")
}