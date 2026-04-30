package models
import "time"
type Especialidad struct {
    ID *int `json:"id"`
    NombreEspecialidad *string `json:"nombre_especialidad"`
    Activo *bool `json:"activo"`
    FechaCreacion *time.Time `json:"fecha_creacion"`     
    FechaModificacion *time.Time `json:"fecha_modificacion"`  
}
type ProductoVeterinaria struct {
	ID int `json:"id_producto_vet"`
	IDVeterinaria *int `json:"id_veterinaria"`
	NombreProducto *string `json:"nombre_producto"`
	Descripcion *string `json:"descripcion"`
	Precio *float64 `json:"precio"`
	Disponible *bool `json:"disponible"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}