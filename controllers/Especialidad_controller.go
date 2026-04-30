package controllers

import (
	"API_GO_CRUD/config"
	"API_GO_CRUD/models"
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