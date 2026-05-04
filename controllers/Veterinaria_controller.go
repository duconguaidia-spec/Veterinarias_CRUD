package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func GetAllVeterinarias(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_veterinaria, nombre_clinica, direccion, telefono, correo_publico, horario_atencion, calificacion_promedio, id_usuario, aprobado, activo, fecha_creacion, fecha_modificacion FROM "Veterinaria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.Veterinaria
	for rows.Next() {
		var v models.Veterinaria
		if err := rows.Scan(&v.ID, &v.NombreClinica, &v.Direccion, &v.Telefono, &v.CorreoPublico, &v.HorarioAtencion, &v.CalificacionPromedio, &v.IDUsuario, &v.Aprobado, &v.Activo, &v.FechaCreacion, &v.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, v)
	}
	respondJSON(w, 200, list)
}

func GetVeterinariaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var v models.Veterinaria
	err := config.DB.QueryRow(`SELECT id_veterinaria, nombre_clinica, direccion, telefono, correo_publico, horario_atencion, calificacion_promedio, id_usuario, aprobado, activo, fecha_creacion, fecha_modificacion FROM "Veterinaria" WHERE id_veterinaria=$1`, id).Scan(&v.ID, &v.NombreClinica, &v.Direccion, &v.Telefono, &v.CorreoPublico, &v.HorarioAtencion, &v.CalificacionPromedio, &v.IDUsuario, &v.Aprobado, &v.Activo, &v.FechaCreacion, &v.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Veterinaria no encontrada"})
		return
	}
	respondJSON(w, 200, v)
}

func CreateVeterinaria(w http.ResponseWriter, r *http.Request) {
	var v models.Veterinaria
	json.NewDecoder(r.Body).Decode(&v)
	err := config.DB.QueryRow(`INSERT INTO "Veterinaria" (nombre_clinica, direccion, telefono, correo_publico, horario_atencion, calificacion_promedio, id_usuario, aprobado, activo) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id_veterinaria`,
		v.NombreClinica, v.Direccion, v.Telefono, v.CorreoPublico, v.HorarioAtencion, v.CalificacionPromedio, v.IDUsuario, v.Aprobado, v.Activo).Scan(&v.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, v)
}

func UpdateVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var v models.Veterinaria
	json.NewDecoder(r.Body).Decode(&v)
	_, err := config.DB.Exec(`UPDATE "Veterinaria" SET nombre_clinica=$1, direccion=$2, telefono=$3, correo_publico=$4, horario_atencion=$5, calificacion_promedio=$6, id_usuario=$7, aprobado=$8, activo=$9 WHERE id_veterinaria=$10`,
		v.NombreClinica, v.Direccion, v.Telefono, v.CorreoPublico, v.HorarioAtencion, v.CalificacionPromedio, v.IDUsuario, v.Aprobado, v.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Veterinaria actualizada"})
}

func DeleteVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "Veterinaria" WHERE id_veterinaria=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Veterinaria eliminada"})
}