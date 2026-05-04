package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllResenasVeterinaria(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_resena, id_veterinaria, id_usuario, calificacion, comentario, fecha_creacion, fecha_modificacion FROM "ResenaVeterinaria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.ResenaVeterinaria
	for rows.Next() {
		var rv models.ResenaVeterinaria
		if err := rows.Scan(&rv.ID, &rv.IDVeterinaria, &rv.IDUsuario, &rv.Calificacion, &rv.Comentario, &rv.FechaCreacion, &rv.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, rv)
	}
	respondJSON(w, 200, list)
}

func GetResenaVeterinariaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var rv models.ResenaVeterinaria
	err := config.DB.QueryRow(`SELECT id_resena, id_veterinaria, id_usuario, calificacion, comentario, fecha_creacion, fecha_modificacion FROM "ResenaVeterinaria" WHERE id_resena=$1`, id).Scan(&rv.ID, &rv.IDVeterinaria, &rv.IDUsuario, &rv.Calificacion, &rv.Comentario, &rv.FechaCreacion, &rv.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Reseña no encontrada"})
		return
	}
	respondJSON(w, 200, rv)
}

func CreateResenaVeterinaria(w http.ResponseWriter, r *http.Request) {
	var rv models.ResenaVeterinaria
	json.NewDecoder(r.Body).Decode(&rv)
	err := config.DB.QueryRow(`INSERT INTO "ResenaVeterinaria" (id_veterinaria, id_usuario, calificacion, comentario) VALUES ($1,$2,$3,$4) RETURNING id_resena`,
		rv.IDVeterinaria, rv.IDUsuario, rv.Calificacion, rv.Comentario).Scan(&rv.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, rv)
}

func UpdateResenaVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var rv models.ResenaVeterinaria
	json.NewDecoder(r.Body).Decode(&rv)
	_, err := config.DB.Exec(`UPDATE "ResenaVeterinaria" SET id_veterinaria=$1, id_usuario=$2, calificacion=$3, comentario=$4 WHERE id_resena=$5`,
		rv.IDVeterinaria, rv.IDUsuario, rv.Calificacion, rv.Comentario, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Reseña actualizada"})
}

func DeleteResenaVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "ResenaVeterinaria" WHERE id_resena=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Reseña eliminada"})
}