## Especificaciones Técnicas

### Tecnologías Implementadas

* [Golang](https://go.dev/)
* [Gorilla Mux](https://github.com/gorilla/mux)
* [PostgreSQL](https://www.postgresql.org/)
* [lib/pq](https://github.com/lib/pq)

## Variables de Entorno

Las variables de conexión se configuran en `config/db.go`:
VETERINARIAS_CRUD_PGHOST=[dirección de la base de datos]
VETERINARIAS_CRUD_PGPORT=[puerto de conexión con la base de datos]
VETERINARIAS_CRUD_PGUSER=[usuario con acceso a la base de datos]
VETERINARIAS_CRUD_PGPASS=[password del usuario]
VETERINARIAS_CRUD_PGDB=[nombre de la base de datos]
VETERINARIAS_CRUD_PGSCHEMA=[esquema donde se ubican las tablas]
VETERINARIAS_CRUD_HTTP_PORT=[puerto de ejecución del servidor]

## Ejecución del Proyecto

```bash
# 1. Clonar el repositorio
git clone https://github.com/tu_usuario/veterinarias_crud

# 2. Moverse a la carpeta del repositorio
cd veterinarias_crud

# 3. Instalar dependencias
go mod tidy

# 4. Configurar las variables en config/db.go con los datos de conexión

# 5. Ejecutar el proyecto
go run main.go
```

## Endpoints

### Veterinarias
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/veterinarias` | Obtiene todas las veterinarias |
| GET | `/veterinarias/{id}` | Obtiene una veterinaria por ID |
| POST | `/veterinarias` | Crea una nueva veterinaria |
| PUT | `/veterinarias/{id}` | Actualiza una veterinaria por ID |
| DELETE | `/veterinarias/{id}` | Elimina una veterinaria por ID |

### Especialidades
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/especialidades` | Obtiene todas las especialidades |
| GET | `/especialidades/{id}` | Obtiene una especialidad por ID |
| POST | `/especialidades` | Crea una nueva especialidad |
| PUT | `/especialidades/{id}` | Actualiza una especialidad por ID |
| DELETE | `/especialidades/{id}` | Elimina una especialidad por ID |

### Servicios Generales
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/servicios-generales` | Obtiene todos los servicios generales |
| GET | `/servicios-generales/{id}` | Obtiene un servicio general por ID |
| POST | `/servicios-generales` | Crea un nuevo servicio general |
| PUT | `/servicios-generales/{id}` | Actualiza un servicio general por ID |
| DELETE | `/servicios-generales/{id}` | Elimina un servicio general por ID |

### Veterinaria - Especialidad
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/veterinaria-especialidad` | Obtiene todas las relaciones |
| GET | `/veterinaria-especialidad/{id}` | Obtiene una relación por ID |
| POST | `/veterinaria-especialidad` | Crea una nueva relación |
| PUT | `/veterinaria-especialidad/{id}` | Actualiza una relación por ID |
| DELETE | `/veterinaria-especialidad/{id}` | Elimina una relación por ID |

### Veterinaria - Servicio
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/veterinaria-servicio` | Obtiene todas las relaciones |
| GET | `/veterinaria-servicio/{id}` | Obtiene una relación por ID |
| POST | `/veterinaria-servicio` | Crea una nueva relación |
| PUT | `/veterinaria-servicio/{id}` | Actualiza una relación por ID |
| DELETE | `/veterinaria-servicio/{id}` | Elimina una relación por ID |

### Productos Veterinaria
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/productos-veterinaria` | Obtiene todos los productos |
| GET | `/productos-veterinaria/{id}` | Obtiene un producto por ID |
| POST | `/productos-veterinaria` | Crea un nuevo producto |
| PUT | `/productos-veterinaria/{id}` | Actualiza un producto por ID |
| DELETE | `/productos-veterinaria/{id}` | Elimina un producto por ID |

### Reseñas Veterinaria
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/resenas-veterinaria` | Obtiene todas las reseñas |
| GET | `/resenas-veterinaria/{id}` | Obtiene una reseña por ID |
| POST | `/resenas-veterinaria` | Crea una nueva reseña |
| PUT | `/resenas-veterinaria/{id}` | Actualiza una reseña por ID |
| DELETE | `/resenas-veterinaria/{id}` | Elimina una reseña por ID |

### Servicios Veterinaria
| Método | Endpoint | Descripción |
|--------|----------|-------------|
| GET | `/servicios-veterinaria` | Obtiene todos los servicios |
| GET | `/servicios-veterinaria/{id}` | Obtiene un servicio por ID |
| POST | `/servicios-veterinaria` | Crea un nuevo servicio |
| PUT | `/servicios-veterinaria/{id}` | Actualiza un servicio por ID |
| DELETE | `/servicios-veterinaria/{id}` | Elimina un servicio por ID |

## Ejemplos de Uso

### POST /veterinarias
```bash
localhost:8083/veterinarias 
{
  "nombre_clinica": "Clinica Veterinaria El Bosque",
  "direccion": "Calle 45 # 23-10",
  "telefono": "3001234567",
  "correo_publico": "contacto@elbosque.com",
  "horario_atencion": "Lunes a Viernes 8am - 6pm",
  "calificacion_promedio": 4.5,
  "id_usuario": 1,
  "aprobado": true,
  "activo": true
}'
```

### POST /especialidades
```bash
localhost:8083/especialidades 
{
  "nombre_especialidad": "Dermatología",
  "activo": true
}'
```

### POST /servicios-generales
```bash
localhost:8083/servicios-generales 
{
  "nombre_servicio": "Vacunación",
  "descripcion": "Servicio de vacunación para mascotas",
  "activo": true
}'
```

### POST /veterinaria-especialidad
```bash
localhost:8083/veterinaria-especialidad 
{
  "id_veterinaria": 1,
  "id_especialidad": 2,
  "activo": true
}'
```

### POST /veterinaria-servicio
```bash
localhost:8083/veterinaria-servicio 
{
  "id_veterinaria": 1,
  "id_servicio_general": 2,
  "activo": true
}'
```

### POST /productos-veterinaria
```bash
localhost:8083/productos-veterinaria \
{
  "id_veterinaria": 1,
  "nombre_producto": "Antipulgas Premium",
  "descripcion": "Tratamiento antipulgas para perros",
  "precio": 35000.00,
  "disponible": true
}'
```

### POST /resenas-veterinaria
```bash
localhost:8083/resenas-veterinaria \
{
  "id_veterinaria": 1,
  "id_usuario": 3,
  "calificacion": 5,
  "comentario": "Excelente atención y servicio"
}'
```

### POST /servicios-veterinaria
```bash
localhost:8083/servicios-veterinaria \
{
  "id_veterinaria": 1,
  "nombre_servicio": "Consulta General",
  "descripcion": "Consulta médica general para mascotas",
  "precio": 50000.00,
  "activo": true
}'
```

## Base de Datos

* **Motor:** PostgreSQL
* **Base de datos:** AgroCampo
* **Schema:** Veterinarias
* **Tablas:** Veterinaria, Especialidad, ServicioGeneral, tr_VeterinariaEspecialidad, tr_VeterinariaServicio, ProductoVeterinaria, ResenaVeterinaria, ServicioVeterinaria
