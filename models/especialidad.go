package models
import "time"
type Especialidad struct {
    ID *int `json:"id"`
    Nombre_especialidad *string `json:"nombre_especialidad"`
    Activo *bool `json:"activo"`
    FechaCreacion *time.Time `json:"fecha_creacion"`     
    FechaModificacion *time.Time `json:"fecha_modificacion"`  
}