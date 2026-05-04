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
type ResenaVeterinaria struct {
	ID int `json:"id_resena"`
	IDVeterinaria *int `json:"id_veterinaria"`
	IDUsuario *int `json:"id_usuario"`
	Calificacion *int `json:"calificacion"`
	Comentario *string `json:"comentario"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}
type ServicioGeneral struct {
	ID int `json:"id_servicio_general"`
	NombreServicio *string `json:"nombre_servicio"`
	Descripcion *string `json:"descripcion"`
	Activo *bool `json:"activo"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}
type ServicioVeterinaria struct {
	ID int `json:"id_servicio"`
	IDVeterinaria *int `json:"id_veterinaria"`
	NombreServicio *string `json:"nombre_servicio"`
	Descripcion *string `json:"descripcion"`
	Precio *float64 `json:"precio"`
	Activo *bool `json:"activo"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}
type TrVeterinariaEspecialidad struct {
	ID int `json:"id_vet_especialidad"`
	IDVeterinaria *int `json:"id_veterinaria"`
	IDEspecialidad *int `json:"id_especialidad"`
	Activo *bool `json:"activo"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}
type TrVeterinariaServicio struct {
	ID int `json:"id_vet_servicio"`
	IDVeterinaria *int `json:"id_veterinaria"`
	IDServicioGeneral *int `json:"id_servicio_general"`
	Activo *bool `json:"activo"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}
type Veterinaria struct {
	ID int `json:"id_veterinaria"`
	NombreClinica *string `json:"nombre_clinica"`
	Direccion *string `json:"direccion"`
	Telefono *string `json:"telefono"`
	CorreoPublico *string `json:"correo_publico"`
	HorarioAtencion *string `json:"horario_atencion"`
	CalificacionPromedio *float64  `json:"calificacion_promedio"`
	IDUsuario *int `json:"id_usuario"`
	Aprobado *bool `json:"aprobado"`
	Activo *bool `json:"activo"`
	FechaCreacion *time.Time `json:"fecha_creacion"`
	FechaModificacion *time.Time `json:"fecha_modificacion"`
}