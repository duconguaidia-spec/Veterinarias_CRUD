package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllEspecialidades(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_especialidad, nombre_especialidad, activo, fecha_creacion, fecha_modificacion FROM "Especialidad"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.Especialidad
	for rows.Next() {
		var e models.Especialidad
		if err := rows.Scan(&e.ID, &e.NombreEspecialidad, &e.Activo, &e.FechaCreacion, &e.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, e)
	}
	respondJSON(w, 200, list)
}

func GetEspecialidadByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var e models.Especialidad
	err := config.DB.QueryRow(`SELECT id_especialidad, nombre_especialidad, activo, fecha_creacion, fecha_modificacion FROM "Especialidad" WHERE id_especialidad=$1`, id).Scan(&e.ID, &e.NombreEspecialidad, &e.Activo, &e.FechaCreacion, &e.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Especialidad no encontrada"})
		return
	}
	respondJSON(w, 200, e)
}
func CreateEspecialidad(w http.ResponseWriter, r *http.Request) {
	var e models.Especialidad
	json.NewDecoder(r.Body).Decode(&e)
	err := config.DB.QueryRow(`INSERT INTO "Especialidad" (nombre_especialidad, activo) VALUES ($1,$2) RETURNING id_especialidad`,
		e.NombreEspecialidad, e.Activo).Scan(&e.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, e)
}
func UpdateEspecialidad(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var e models.Especialidad
	json.NewDecoder(r.Body).Decode(&e)
	_, err := config.DB.Exec(`UPDATE "Especialidad" SET nombre_especialidad=$1, activo=$2 WHERE id_especialidad=$3`,
		e.NombreEspecialidad, e.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Especialidad actualizada"})
}
func DeleteEspecialidad(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Especialidad" WHERE id_especialidad=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Especialidad eliminada"})
}