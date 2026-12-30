# Reglas para Agentes de IA — Orrbi

Cualquier modelo o asistente de IA que trabaje en este repositorio debe seguir estas reglas:

1. **No agregar comentarios en el código:**
   - No escribas comentarios (`//`, `/* */`, etc.) en archivos de código nuevo ni al editar archivos existentes, salvo petición explícita del usuario.

2. **Respetar la estructura del proyecto:**
   - Cada feature sigue el patrón `internal/features/<modulo>/{domain.go, repository.go, usecase.go, handler.go}`.
   - Toda creación y validación de entidades `models.*` debe hacerse mediante funciones constructoras (`New<Entidad>`) en `domain.go`, nunca instanciando structs de `models.*` directamente en `usecase.go`.
   - En `repository.go`, usar structs de respuesta personalizados definidos en `domain.go` (nunca modelos originales `models.*`, **nunca structs anónimos o locales dentro de funciones** como `var row struct { ... }`, ni structs auxiliares duplicados para mapear al struct principal; escanear directamente en el struct de `domain.go`) y consultas únicas con `jsonb_agg` / `jsonb_build_object` (`*Raw []byte` + `json.Unmarshal`) para datos anidados. Separar sub-entidades independientes (skills, idiomas, trayectorias, etc.) en métodos propios. Para listados paginados, usar `utils.ParsePagination`, `models.Pagination` y `baseQuery.Session(&gorm.Session{})` (count + data sessions).
   - Usar `helper.TranslateDBError`, `helper.BindJSON`, `helper.RespondError`, `utils.ValidateParamsId` y `errorsx` para el manejo de parámetros y errores.
   - Mantener `json:"-"` en los campos de relación de `internal/models/models.go`.
   - No eliminar físicamente catálogos/datos maestros: usar `Active bool` para desactivar o reactivar (`PATCH /:id/status`).

3. **Pruebas en `test/`:**
   - Todos los archivos de pruebas (`*_test.go`) deben colocarse dentro de la carpeta `test/` en la raíz del proyecto (`package test`), nunca mezclados dentro de `internal/features/<modulo>/`.

4. **Documentar fases y decisiones:**
   - Mantener actualizados los documentos de cada fase en `docs/plans/`.
   - Registrar cada nueva idea, análisis y decisión técnica/de producto en un archivo `.md` dedicado dentro de `docs/desicions/`.
