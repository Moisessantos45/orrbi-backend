# Orrbi — Plataforma Inteligente de Empleabilidad Universitaria (Backend)

API REST desarrollada en **Go** para conectar a **estudiantes, egresados y candidatos externos** con **empresas validadas por la universidad**, incorporando recomendación híbrida con vectores semánticos (`pgvector`), geolocalización (`PostGIS`), seguimiento transparente de postulaciones, evaluación de viabilidad de vacantes, generación de CV en PDF (`Typst` / `LaTeX`) y analíticas institucionales.

## Ecosistema del Proyecto

| Componente | Repositorio | Descripción |
| :--- | :--- | :--- |
| **Backend (este repo)** | `orrbi` | API REST en Go (Gin, GORM, PostgreSQL + PostGIS + pgvector, Redis) |
| **Frontend** | [Moisessantos45/orrbi-frontend](https://github.com/Moisessantos45/orrbi-frontend) | Interfaz web para candidatos, empresas y personal universitario |
| **Microservicio de Embeddings** | [Moisessantos45/gen-vec](https://github.com/Moisessantos45/gen-vec) | Servicio en Python (`PHYTON_API`) encargado de generar vectores semánticos de 384 dimensiones (`/embed`) |

---

## El Problema

Las bolsas de trabajo tradicionales y universitarias suelen fallar en cinco puntos críticos:

1. **Opacidad y *ghosting* en las postulaciones:** los candidatos se postulan y rara vez reciben retroalimentación o visibilidad clara de en qué etapa va su proceso ni si la empresa suele responder.
2. **Vacantes mal estructuradas o incompletas:** muchas ofertas omiten salario, responsabilidades o habilidades claras, reduciendo la calidad de las postulaciones y saturando a los coordinadores universitarios con revisiones manuales repetitivas.
3. **Búsqueda por texto plano poco efectiva:** buscar solo por palabras clave ignora la afinidad semántica real entre el perfil académico/profesional del candidato y lo que exige la vacante.
4. **Falta de gobernanza universitaria:** sin un flujo auditable de aprobación de empresas y vacantes (ni separación por audiencia: *estudiantes, egresados, externos*), es difícil garantizar vacantes confiables para la comunidad universitaria.
5. **Restricciones de infraestructura real:** muchas instituciones operan en servidores modestos (ej. **16 GB RAM, CPU Intel Pentium, entorno Windows o Linux**), donde desplegar LLMs locales pesados o brokers complejos resulta inviable.

---

## La Solución y Cómo lo Resuelve Orrbi

Orrbi ataca cada problema con un enfoque práctico, auditable y ligero en recursos:

| Problema | Solución implementada en Orrbi |
| :--- | :--- |
| **Opacidad en el proceso** | Historial completo de estatus (`postulation_status_logs`) con notas de feedback (`review_notes`), notificaciones por correo, evaluaciones anónimas de 4 criterios (`postulation_reviews`) al finalizar/cerrar la vacante y métricas públicas de transparencia por empresa (`response_rate`, `avg_response_hours`). |
| **Vacantes incompletas o duplicadas** | Motor de **auto-etiquetado de skills** en Go (sin falsos positivos), detector de vacantes similares con `pgvector`, y **Evaluador Híbrido de Viabilidad** (reglas objetivas + centroides de las 20 mejores y 20 peores vacantes) con feedback accionable y rechazo automático configurable (`OFFER_AUTO_REJECT_MIN_SCORE`). |
| **Búsqueda rígida** | **Match Híbrido (`pgvector` + SQL + PostGIS)** que combina similitud vectorial, skills *must-have* vs *nice-to-have*, nivel numérico de idiomas (`level_rank`), preferencias y cercanía geográfica; además de **Match Inverso** (ranking de postulantes + candidatos sugeridos), **Explicabilidad del Match** (`highlights` / `gaps`) y **Recomendador de Skills ("Qué aprender")**. |
| **Gobernanza universitaria** | Roles estrictos (`admin`, `manager`, `coordinator`, `company`, `student`, `graduate`, `external`), flujos de aprobación auditables con historial para empresas (`company_approval_logs`) y vacantes (`job_offer_approval_logs`), y soporte multi-reclutador (`company_members`). |
| **Creación de CV y analíticas** | **Generador de CV en PDF** con **Typst** habilitado por defecto (compila en ~100 ms, binario portátil para Linux/Windows) y **LaTeX** opcional vía variable de entorno; más un módulo `analytics` con métricas listas para gráficas cacheadas en Redis. |
| **Hardware modesto (Pentium / 16 GB RAM)** | Cero LLMs locales pesados: embeddings asíncronos mediante **Redis Streams** (1 worker hacia `PHYTON_API`), semáforos de concurrencia y `nice` en compilación PDF, caché Redis en catálogos y analíticas, y consultas SQL en un solo viaje con `jsonb_agg` / `jsonb_build_object`. |

---

## Arquitectura del Sistema

```mermaid
flowchart LR
    Client["Web / Mobile Clients"] -->|"HTTPS + PASETO Bearer"| API["Gin HTTP Server + Middlewares"]
    API -->|"Auth / Rate Limit / Cache / Idempotency"| Redis["Redis 7 (Cache + Streams)"]
    API -->|"GORM + SQL + jsonb_agg"| PG["PostgreSQL (PostGIS + pgvector)"]
    Redis -->|"Redis Streams Worker"| Emb["PHYTON_API (/embed 384d)"]
    Emb -->|"Vectores 384d"| PG
    API -->|"Sandbox + Semáforos"| PDF["Typst / LaTeX (Opcional)"]
    API -->|"Async Mailer Pool"| Mail["Resend / SMTP"]
```

### Arquitectura por Features (4 Capas)

Cada módulo de negocio vive aislado en `internal/features/<modulo>/` siguiendo estrictamente una arquitectura en 4 capas (Clean Architecture pragmática):

```text
HTTP Request
   │
   ▼
handler.go      → Binding/validación HTTP (Gin), extracción de JWT e IDs de ruta
   │
   ▼
usecase.go      → Reglas de negocio, permisos, transacciones, caché Redis y colas
   │
   ▼
domain.go       → DTOs, constructores de entidades (New<Entidad>), reglas puras e interfaces
   │
   ▼
repository.go   → Persistencia PostgreSQL/GORM, consultas SQL optimizadas y traducción de errores
```

### Patrones y Prácticas Aplicadas

- **Feature-Based Modular Monolith:** 11 módulos cohesivos y desacoplados con interfaces `Repository` y `Service`.
- **Domain Constructors (`New<Entidad>`):** la capa `usecase` nunca instancia modelos `models.*` directamente; toda creación y validación vive en `domain.go`.
- **Single-Query Projection (`jsonb_agg` / `jsonb_build_object`):** evita problemas N+1 devolviendo estructuras personalizadas (DTOs) en una sola consulta SQL y manteniendo `json:"-"` en relaciones GORM.
- **Paginación con sesiones clonadas:** `baseQuery.Session(&gorm.Session{})` separando `countSession` y `dataSession` con retorno temprano cuando `total == 0`.
- **Soft-Disable en catálogos:** sin borrados físicos en datos maestros (`active: bool` con `PATCH /:id/status`).
- **Seguridad en profundidad:** tokens **PASETO** (access + refresh separados para web/móvil + tokens de un solo uso), **2FA TOTP**, `RateLimiterRedis` distribuido, `IdempotencyMiddleware`, `OptionalAuthMiddleware` y sandbox estático + `bwrap` (Linux) para compilación de documentos.
- **Multiplataforma Linux / Windows:** compilación condicional mediante sufijos nativos de Go (`sandbox_linux.go` / `sandbox_windows.go`) verificada con cross-compilation `GOOS=windows GOARCH=amd64`.

---

## Estructura del Proyecto

```text
orrbi/
├── main.go                          # Punto de entrada, middlewares globales y graceful shutdown
├── config/
│   ├── redis.go                     # Cliente Redis
│   └── db/
│       ├── connection.go            # Conexión PostgreSQL (pgx/GORM)
│       ├── initialize.go            # AutoMigrate, extensiones e índices HNSW
│       └── seed.go                  # Seed transaccional de países, estados y ciudades desde JSON
├── internal/
│   ├── features/
│   │   ├── analytics/               # KPIs, series temporales, brecha curricular, salarios, geo y embudo
│   │   ├── auth/                    # Registro, login web/móvil, PASETO, 2FA TOTP, recuperación
│   │   ├── candidate/               # Perfil de candidato, académico, skills, idiomas, trayectorias, CV
│   │   ├── catalog/                 # Catálogos paginados con caché Redis y alta/baja lógica
│   │   ├── company/                 # Perfil de empresa, logotipo, reenvío y miembros reclutadores
│   │   ├── cv_builder/              # Generador y compilador de CV en PDF (Typst + LaTeX opcional)
│   │   ├── job_offer/               # Vacantes, PostGIS, auto-etiquetado, duplicados y viabilidad
│   │   ├── match/                   # Feed híbrido, interacciones, match inverso, explain y recomendaciones
│   │   ├── postulation/             # Postulaciones, feedback, historial, evaluaciones y transparencia
│   │   ├── staff/                   # Gestión de staff, aprobación de empresas y usuarios internos
│   │   └── storage/                 # Servicio seguro de archivos (imágenes y PDFs)
│   ├── models/models.go             # 37 entidades GORM (incluyendo PostGIS y pgvector)
│   ├── routes/                      # Registro modular de rutas y dependencias (deps.go)
│   └── shared/
│       ├── embeddings/              # Productor y consumidor Redis Streams hacia PHYTON_API
│       ├── errorsx/                 # Errores de dominio tipados
│       ├── helper/                  # BindJSON, RespondError y TranslateDBError
│       ├── middleware/              # Auth, OptionalAuth, RequireRoles, RateLimiter, Idempotency
│       ├── scheduler/               # Scheduler periódico con Asynq y zona horaria local
│       ├── templates/               # Plantillas HTML de correo
│       └── utils/                   # PASETO, paginación, almacenamiento seguro, Mailer
├── sql/                             # Scripts SQL idempotentes de catálogos, UASLP, PostGIS y seeds
└── docs/
    ├── api/                         # Documentación detallada por módulo de la API
    ├── plans/                       # Bitácora técnica de las 19 fases implementadas
    └── data/                        # Catálogo geográfico JSON, zonas/carreras UASLP y datos de prueba
```

---

## Tecnologías Principales

| Categoría | Tecnología |
| :--- | :--- |
| **Lenguaje y Framework** | Go (`1.27`), Gin (`v1.12`) |
| **Base de Datos y ORM** | PostgreSQL, GORM (`v1.31`), `pgx/v5` |
| **Extensiones SQL** | `pgvector` (vectores 384d + índices HNSW), `PostGIS` (`geography(Point, 4326)` + índice GiST) |
| **Caché y Colas** | Redis (`go-redis/v9`) — caché de catálogos/perfiles/analíticas, sesiones, rate limit y **Redis Streams** |
| **Seguridad y Auth** | PASETO v2 (`o1egl/paseto`), `bcrypt`, 2FA TOTP (`gotp`), `gin-helmet`, CORS |
| **Generación de Documentos** | **Typst** (habilitado por defecto) y **LaTeX / `pdflatex`** (opcional), `bubblewrap` en Linux |
| **Embeddings** | Microservicio externo en Python ([gen-vec](https://github.com/Moisessantos45/gen-vec), variable `PHYTON_API`) consumido de forma asíncrona |
| **Notificaciones** | `resend-go` (pool de workers asíncrono `utils.Mailer`) |

---

## Instalación y Puesta en Marcha

### 1. Requisitos previos
- **Go 1.24+**
- **PostgreSQL 15+** con extensiones `postgis` y `vector` (`pgvector`) habilitadas en la base de datos.
- **Redis 6+**
- **Typst** (`typst` en Linux o `typst.exe` en Windows) para el generador de CV.
- *(Opcional)* Microservicio de embeddings [gen-vec](https://github.com/Moisessantos45/gen-vec) (`PHYTON_API`) exponiendo `POST /embed`.

### 2. Variables de entorno (`.env`)

```env
GO_ENV=dev
HOST_PORT=8080
HOST_URL_DEV=http://localhost:3000
HOST_URL_PROD=https://tu-dominio.edu.mx

DB_HOST=localhost
DB_PORT=5432
DB_USER=dev_moy
DB_PASSWORD=tu_password
DB_NAME=orrbi

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=

PASETO_SYMMETRIC_KEY=clave_secreta_de_32_caracteres_minimo
PHYTON_API=http://127.0.0.1:8001

ENABLE_TYPST=true
ENABLE_LATEX=false
TYPST_BIN=typst
LATEX_BIN=pdflatex
CV_MAX_CONCURRENT_TYPST=2
CV_MAX_CONCURRENT_LATEX=1

OFFER_AUTO_REJECT_MIN_SCORE=40
```

### 3. Habilitar extensiones y migrar tablas

En PostgreSQL (como superusuario):
```sql
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS vector;
```

Al iniciar el servidor por primera vez, `db.InitializeDatabase()` ejecuta `AutoMigrate` sobre los 37 modelos y crea los índices vectoriales HNSW.

### 4. Cargar seeds SQL

```bash
psql -h localhost -U dev_moy -d orrbi --single-transaction -f ./sql/01_seed_catalogs.sql
psql -h localhost -U dev_moy -d orrbi --single-transaction -f ./sql/02_seed_campuses_faculties.sql
psql -h localhost -U dev_moy -d orrbi --single-transaction -f ./sql/03_job_offers_location_postgis.sql
psql -h localhost -U dev_moy -d orrbi --single-transaction -f ./sql/04_seed_admin.sql
psql -h localhost -U dev_moy -d orrbi --single-transaction -f ./sql/05_seed_careers_uaslp.sql
```

### 5. Ejecutar, compilar y probar

```bash
# Ejecutar en desarrollo
go run main.go

# Ejecutar pruebas
go test -v ./...

# Compilar para Linux
go build -o orrbi .

# Compilar para Windows (cross-compile desde Linux)
GOOS=windows GOARCH=amd64 go build -o orrbi.exe .
```

---

## Documentación Adicional

- **Referencia completa de endpoints:** [docs/api/README.md](docs/api/README.md)
- **Bitácora de fases y decisiones técnicas (Fases 01–18):** [docs/plans/README.md](docs/plans/README.md)
- **Hoja de ruta de mejoras futuras:** [docs/plans/16-sugerencias-inteligencia-y-funcionalidades.md](docs/plans/16-sugerencias-inteligencia-y-funcionalidades.md)
- **Datos ficticios de prueba (empresas, vacantes y usuarios):** [docs/data/empresas_ficticias.md](docs/data/empresas_ficticias.md) y [docs/data/datos_prueba_vacantes_usuarios.md](docs/data/datos_prueba_vacantes_usuarios.md)

---

## Licencia

Consulta el archivo [LICENSE](LICENSE) para más detalles.
