package routes

import (
	"VETERINARIAS_CRUD/controllers"
	"github.com/gorilla/mux"
)

func RegisterAllRoutes(r *mux.Router) {
	r.HandleFunc("/especialidades", controllers.GetAllEspecialidades).Methods("GET")
	r.HandleFunc("/especialidades/{id}", controllers.GetEspecialidadByID).Methods("GET")
	r.HandleFunc("/especialidades", controllers.CreateEspecialidad).Methods("POST")
	r.HandleFunc("/especialidades/{id}", controllers.UpdateEspecialidad).Methods("PUT")
	r.HandleFunc("/especialidades/{id}", controllers.DeleteEspecialidad).Methods("DELETE")

	r.HandleFunc("/productosveterinaria", controllers.GetAllProductosVeterinaria).Methods("GET")
	r.HandleFunc("/productosveterinaria/{id}", controllers.GetProductoVeterinariaByID).Methods("GET")
	r.HandleFunc("/productosveterinaria", controllers.CreateProductoVeterinaria).Methods("POST")
	r.HandleFunc("/productosveterinaria/{id}", controllers.UpdateProductoVeterinaria).Methods("PUT")
	r.HandleFunc("/productosveterinaria/{id}", controllers.DeleteProductoVeterinaria).Methods("DELETE")

	r.HandleFunc("/resenasveterinaria", controllers.GetAllResenasVeterinaria).Methods("GET")
	r.HandleFunc("/resenasveterinaria/{id}", controllers.GetResenaVeterinariaByID).Methods("GET")
	r.HandleFunc("/resenasveterinaria", controllers.CreateResenaVeterinaria).Methods("POST")
	r.HandleFunc("/resenasveterinaria/{id}", controllers.UpdateResenaVeterinaria).Methods("PUT")
	r.HandleFunc("/resenasveterinaria/{id}", controllers.DeleteResenaVeterinaria).Methods("DELETE")

	r.HandleFunc("/serviciosveterinaria", controllers.GetAllServiciosVeterinaria).Methods("GET")
	r.HandleFunc("/serviciosveterinaria/{id}", controllers.GetServicioVeterinariaByID).Methods("GET")
	r.HandleFunc("/serviciosveterinaria", controllers.CreateServicioVeterinaria).Methods("POST")
	r.HandleFunc("/serviciosveterinaria/{id}", controllers.UpdateServicioVeterinaria).Methods("PUT")
	r.HandleFunc("/serviciosveterinaria/{id}", controllers.DeleteServicioVeterinaria).Methods("DELETE")

	r.HandleFunc("/veterinariaespecialidad", controllers.GetAllTrVeterinariaEspecialidad).Methods("GET")
	r.HandleFunc("/veterinariaespecialidad/{id}", controllers.GetTrVeterinariaEspecialidadByID).Methods("GET")
	r.HandleFunc("/veterinariaespecialidad", controllers.CreateTrVeterinariaEspecialidad).Methods("POST")
	r.HandleFunc("/veterinariaespecialidad/{id}", controllers.UpdateTrVeterinariaEspecialidad).Methods("PUT")
	r.HandleFunc("/veterinariaespecialidad/{id}", controllers.DeleteTrVeterinariaEspecialidad).Methods("DELETE")

	r.HandleFunc("/veterinariaservicio", controllers.GetAllTrVeterinariaServicio).Methods("GET")
	r.HandleFunc("/veterinariaservicio/{id}", controllers.GetTrVeterinariaServicioByID).Methods("GET")
	r.HandleFunc("/veterinariaservicio", controllers.CreateTrVeterinariaServicio).Methods("POST")
	r.HandleFunc("/veterinariaservicio/{id}", controllers.UpdateTrVeterinariaServicio).Methods("PUT")
	r.HandleFunc("/veterinariaservicio/{id}", controllers.DeleteTrVeterinariaServicio).Methods("DELETE")

	r.HandleFunc("/veterinarias", controllers.GetAllVeterinarias).Methods("GET")
	r.HandleFunc("/veterinarias/{id}", controllers.GetVeterinariaByID).Methods("GET")
	r.HandleFunc("/veterinarias", controllers.CreateVeterinaria).Methods("POST")
	r.HandleFunc("/veterinarias/{id}", controllers.UpdateVeterinaria).Methods("PUT")
	r.HandleFunc("/veterinarias/{id}", controllers.DeleteVeterinaria).Methods("DELETE")

	r.HandleFunc("/servicios-generales", controllers.GetAllServiciosGenerales).Methods("GET")
	r.HandleFunc("/servicios-generales/{id}", controllers.GetServicioGeneralByID).Methods("GET")
	r.HandleFunc("/servicios-generales", controllers.CreateServicioGeneral).Methods("POST")
	r.HandleFunc("/servicios-generales/{id}", controllers.UpdateServicioGeneral).Methods("PUT")
	r.HandleFunc("/servicios-generales/{id}", controllers.DeleteServicioGeneral).Methods("DELETE")
}