package controllers

import (
	"VETERINARIAS_CRUD/config"
	"VETERINARIAS_CRUD/models"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func GetAllProductosVeterinaria(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`SELECT id_producto_vet, id_veterinaria, nombre_producto, descripcion, precio, disponible, fecha_creacion, fecha_modificacion FROM "ProductoVeterinaria"`)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var list []models.ProductoVeterinaria
	for rows.Next() {
		var p models.ProductoVeterinaria
		if err := rows.Scan(&p.ID, &p.IDVeterinaria, &p.NombreProducto, &p.Descripcion, &p.Precio, &p.Disponible, &p.FechaCreacion, &p.FechaModificacion); err != nil {
			respondJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		list = append(list, p)
	}
	respondJSON(w, 200, list)
}

func GetProductoVeterinariaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.ProductoVeterinaria
	err := config.DB.QueryRow(`SELECT id_producto_vet, id_veterinaria, nombre_producto, descripcion, precio, disponible, fecha_creacion, fecha_modificacion FROM "ProductoVeterinaria" WHERE id_producto_vet=$1`, id).Scan(&p.ID, &p.IDVeterinaria, &p.NombreProducto, &p.Descripcion, &p.Precio, &p.Disponible, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Producto no encontrado"})
		return
	}
	respondJSON(w, 200, p)
}

func CreateProductoVeterinaria(w http.ResponseWriter, r *http.Request) {
	var p models.ProductoVeterinaria
	json.NewDecoder(r.Body).Decode(&p)
	err := config.DB.QueryRow(`INSERT INTO "ProductoVeterinaria" (id_veterinaria, nombre_producto, descripcion, precio, disponible) VALUES ($1,$2,$3,$4,$5) RETURNING id_producto_vet`,
		p.IDVeterinaria, p.NombreProducto, p.Descripcion, p.Precio, p.Disponible).Scan(&p.ID)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 201, p)
}

func UpdateProductoVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.ProductoVeterinaria
	json.NewDecoder(r.Body).Decode(&p)
	_, err := config.DB.Exec(`UPDATE "ProductoVeterinaria" SET id_veterinaria=$1, nombre_producto=$2, descripcion=$3, precio=$4, disponible=$5 WHERE id_producto_vet=$6`,
		p.IDVeterinaria, p.NombreProducto, p.Descripcion, p.Precio, p.Disponible, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Producto actualizado"})
}

func DeleteProductoVeterinaria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	_, err := config.DB.Exec(`DELETE FROM "ProductoVeterinaria" WHERE id_producto_vet=$1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	respondJSON(w, 200, map[string]string{"message": "Producto eliminado"})
}