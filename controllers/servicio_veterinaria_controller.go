package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllServiciosVeterinaria(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_servicio, id_veterinaria, nombre_servicio, descripcion, precio, activo, fecha_creacion, fecha_modificacion FROM "ServicioVeterinaria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.ServicioVeterinaria
	for rows.Next() {
		var s models.ServicioVeterinaria
		if err := rows.Scan(&s.ID, &s.IDVeterinaria, &s.NombreServicio, &s.Descripcion, &s.Precio, &s.Activo, &s.FechaCreacion, &s.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, s)
	}
	respondJSON(w, 200, list)
}

func GetServicioVeterinariaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.ServicioVeterinaria
	err := config.DB.QueryRow(`SELECT id_servicio, id_veterinaria, nombre_servicio, descripcion, precio, activo, fecha_creacion, fecha_modificacion FROM "ServicioVeterinaria" WHERE id_servicio=$1`, id).Scan(&s.ID, &s.IDVeterinaria, &s.NombreServicio, &s.Descripcion, &s.Precio, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Servicio no encontrado"})
		return
	}
	respondJSON(w, 200, s)
}

func CreateServicioVeterinaria(w http.ResponseWriter, r *http.Request) {
	var s models.ServicioVeterinaria
	json.NewDecoder(r.Body).Decode(&s)
	err := config.DB.QueryRow(`INSERT INTO "ServicioVeterinaria" (id_veterinaria, nombre_servicio, descripcion, precio, activo) VALUES ($1,$2,$3,$4,$5) RETURNING id_servicio`,
		s.IDVeterinaria, s.NombreServicio, s.Descripcion, s.Precio, s.Activo).Scan(&s.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, s)
}

func UpdateServicioVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.ServicioVeterinaria
	json.NewDecoder(r.Body).Decode(&s)
	_, err := config.DB.Exec(`UPDATE "ServicioVeterinaria" SET id_veterinaria=$1, nombre_servicio=$2, descripcion=$3, precio=$4, activo=$5 WHERE id_servicio=$6`,
		s.IDVeterinaria, s.NombreServicio, s.Descripcion, s.Precio, s.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio actualizado"})
}

func DeleteServicioVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "ServicioVeterinaria" WHERE id_servicio=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio eliminado"})
}