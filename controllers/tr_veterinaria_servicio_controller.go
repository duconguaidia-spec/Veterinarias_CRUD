package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllTrVeterinariaServicio(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_vet_servicio, id_veterinaria, id_servicio_general, activo, fecha_creacion, fecha_modificacion FROM "tr_VeterinariaServicio"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.TrVeterinariaServicio
	for rows.Next() {
		var t models.TrVeterinariaServicio
		if err := rows.Scan(&t.ID, &t.IDVeterinaria, &t.IDServicioGeneral, &t.Activo, &t.FechaCreacion, &t.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, t)
	}
	respondJSON(w, 200, list)
}

func GetTrVeterinariaServicioByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var t models.TrVeterinariaServicio
	err := config.DB.QueryRow(`SELECT id_vet_servicio, id_veterinaria, id_servicio_general, activo, fecha_creacion, fecha_modificacion FROM "tr_VeterinariaServicio" WHERE id_vet_servicio=$1`, id).Scan(&t.ID, &t.IDVeterinaria, &t.IDServicioGeneral, &t.Activo, &t.FechaCreacion, &t.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Registro no encontrado"})
		return
	}
	respondJSON(w, 200, t)
}

func CreateTrVeterinariaServicio(w http.ResponseWriter, r *http.Request) {
	var t models.TrVeterinariaServicio
	json.NewDecoder(r.Body).Decode(&t)
	err := config.DB.QueryRow(`INSERT INTO "tr_VeterinariaServicio" (id_veterinaria, id_servicio_general, activo) VALUES ($1,$2,$3) RETURNING id_vet_servicio`,
		t.IDVeterinaria, t.IDServicioGeneral, t.Activo).Scan(&t.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, t)
}

func UpdateTrVeterinariaServicio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var t models.TrVeterinariaServicio
	json.NewDecoder(r.Body).Decode(&t)
	_, err := config.DB.Exec(`UPDATE "tr_VeterinariaServicio" SET id_veterinaria=$1, id_servicio_general=$2, activo=$3 WHERE id_vet_servicio=$4`,
		t.IDVeterinaria, t.IDServicioGeneral, t.Activo, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Registro actualizado"})
}

func DeleteTrVeterinariaServicio(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "tr_VeterinariaServicio" WHERE id_vet_servicio=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Registro eliminado"})
}