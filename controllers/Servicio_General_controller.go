package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllServiciosGenerales(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_servicio_general, nombre_servicio, descripcion, activo, fecha_creacion, fecha_modificacion FROM "ServicioGeneral"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.ServicioGeneral
	for rows.Next() {
		var s models.ServicioGeneral
		if err := rows.Scan(&s.ID, &s.NombreServicio, &s.Descripcion, &s.Activo, &s.FechaCreacion, &s.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, s)
	}
	respondJSON(w, 200, list)
}

func GetServicioGeneralByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.ServicioGeneral
	err := config.DB.QueryRow(`SELECT id_servicio_general, nombre_servicio, descripcion, activo, fecha_creacion, fecha_modificacion FROM "ServicioGeneral" WHERE id_servicio_general=$1`, id).Scan(&s.ID, &s.NombreServicio, &s.Descripcion, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Servicio no encontrado"})
		return
	}
	respondJSON(w, 200, s)
}

func CreateServicioGeneral(w http.ResponseWriter, r *http.Request) {
	var s models.ServicioGeneral
	json.NewDecoder(r.Body).Decode(&s)
	err := config.DB.QueryRow(`INSERT INTO "ServicioGeneral" (nombre_servicio, descripcion, activo) VALUES ($1,$2,$3) RETURNING id_servicio_general`,
		s.NombreServicio, s.Descripcion, s.Activo).Scan(&s.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, s)
}

func UpdateServicioGeneral(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.ServicioGeneral
	json.NewDecoder(r.Body).Decode(&s)
	_, err := config.DB.Exec(`UPDATE "ServicioGeneral" SET nombre_servicio=$1, descripcion=$2, activo=$3 WHERE id_servicio_general=$4`,
		s.NombreServicio, s.Descripcion, s.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio general actualizado"})
}

func DeleteServicioGeneral(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "ServicioGeneral" WHERE id_servicio_general=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Servicio general eliminado"})
}