package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllTrVeterinariaEspecialidad(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_vet_especialidad, id_veterinaria, id_especialidad, activo, fecha_creacion, fecha_modificacion FROM "tr_VeterinariaEspecialidad"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.TrVeterinariaEspecialidad
	for rows.Next() {
		var t models.TrVeterinariaEspecialidad
		if err := rows.Scan(&t.ID, &t.IDVeterinaria, &t.IDEspecialidad, &t.Activo, &t.FechaCreacion, &t.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, t)
	}
	respondJSON(w, 200, list)
}

func GetTrVeterinariaEspecialidadByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var t models.TrVeterinariaEspecialidad
	err := config.DB.QueryRow(`SELECT id_vet_especialidad, id_veterinaria, id_especialidad, activo, fecha_creacion, fecha_modificacion FROM "tr_VeterinariaEspecialidad" WHERE id_vet_especialidad=$1`, id).Scan(&t.ID, &t.IDVeterinaria, &t.IDEspecialidad, &t.Activo, &t.FechaCreacion, &t.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Registro no encontrado"})
		return
	}
	respondJSON(w, 200, t)
}

func CreateTrVeterinariaEspecialidad(w http.ResponseWriter, r *http.Request) {
	var t models.TrVeterinariaEspecialidad
	json.NewDecoder(r.Body).Decode(&t)
	err := config.DB.QueryRow(`INSERT INTO "tr_VeterinariaEspecialidad" (id_veterinaria, id_especialidad, activo) VALUES ($1,$2,$3) RETURNING id_vet_especialidad`,
		t.IDVeterinaria, t.IDEspecialidad, t.Activo).Scan(&t.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, t)
}

func UpdateTrVeterinariaEspecialidad(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var t models.TrVeterinariaEspecialidad
	json.NewDecoder(r.Body).Decode(&t)
	_, err := config.DB.Exec(`UPDATE "tr_VeterinariaEspecialidad" SET id_veterinaria=$1, id_especialidad=$2, activo=$3 WHERE id_vet_especialidad=$4`,
		t.IDVeterinaria, t.IDEspecialidad, t.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Registro actualizado"})
}

func DeleteTrVeterinariaEspecialidad(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "tr_VeterinariaEspecialidad" WHERE id_vet_especialidad=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Registro eliminado"})
}