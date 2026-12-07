---
name: skill
description: Use when working on AlsaMedic-Api (Go, Gin, PostgreSQL/Supabase, pgx, Redis, Docker) to implement features, review architecture, apply dependency rules, naming conventions, security, CI, and deployment rules.
---

# Skill

## Cuándo usar esta skill

Úsala para cualquier cambio en este repositorio: nuevas features, refactors, revisión de arquitectura, reglas de dependencia, nombres de archivos, seguridad, Docker, CI o despliegue.

## Stack y decisiones base

- Go 1.26, módulo `AlsaMedic-Api`.
- Gin para HTTP.
- PostgreSQL/Supabase como fuente de verdad.
- `pgx/v5` + `pgxpool` para persistencia. Sin ORM.
- Redis solo como caché; nunca fuente de verdad.
- Argon2id para hashes de contraseñas. No bcrypt.
- JWT propio para autenticación.
- Inyección de dependencias manual por constructores.
- Docker sin `docker-compose`.

## Arquitectura

Arquitectura vertical slice + hexagonal por feature.

```text
src/
  core/
    config/
    database/
    security/
  features/
    <feature>/
      domain/
        entities/
        I<Feature>Repository.go
        Errors.go
      application/
        dtos/
          request/
          response/
        use-cases/
      infrastructure/
        adapters/
        controllers/
        routes/
        Dependencies.go
main.go
```

### Regla de dependencia

```text
infrastructure -> application -> domain
```

- `domain` no importa `application` ni `infrastructure`.
- `application` solo depende de `domain` y sus propios DTOs.
- `infrastructure` depende de `application` y `domain`.
- `main.go` es el composition root: solo carga configuración, conecta infraestructura, registra dependencias/rutas y arranca el servidor.
- `main.go` no contiene lógica de negocio.
- Los controllers no contienen lógica de negocio: bindean, validan, llaman al caso de uso, mapean errores y responden.

## Inyección de dependencias y puertos

- Inyección manual por constructores.
- Sin variables globales de dependencias y sin service locator.
- El repositorio del dominio se define como interfaz: `I<Feature>Repository`.
- Una interfaz de repositorio por feature, con los métodos que realmente se usan.
- El adapter de PostgreSQL implementa esa interfaz.
- Los casos de uso reciben la interfaz del repositorio.
- Los controllers pueden depender de los structs concretos de casos de uso.
- No crear interfaces extra para casos de uso ni dividir el repositorio en interfaces por método salvo que exista una necesidad real. Evitar sobreingeniería.
- El wiring de cada feature vive en `infrastructure/Dependencies.go`.

## Nombres y archivos

- Archivos `.go` en PascalCase, excepto `main.go`.
- Un archivo por caso de uso: `Create<Feature>UseCase.go`, `Update<Feature>UseCase.go`, etc.
- Un archivo por controller: `Create<Feature>Controller.go`, `Update<Feature>Controller.go`, etc.
- Paquetes en minúsculas.
- Tipos, structs, interfaces y funciones exportadas en PascalCase.
- Interfaces con prefijo `I`, siguiendo la convención actual del proyecto: `IPeoplesRepository`.
- Tests con sufijo `_test.go`, manteniendo PascalCase en el nombre base.
- No crear archivos nuevos si basta editar uno existente.

## API

- Rutas bajo `/api/v1`.
- Recursos REST: `POST`, `GET`, `PUT`, `DELETE`.
- Auth: `POST /api/v1/auth/register`, `POST /api/v1/auth/login`, `GET /api/v1/auth/me`.
- `GET /auth/me` requiere `Authorization: Bearer <token>`.
- IDs como string UUID.
- Fechas en formato `YYYY-MM-DD` para fechas de nacimiento.
- Códigos de estado: `200`, `201`, `204`, `400`, `401`, `404`, `409`, `500`.
- Errores JSON con forma `{ "error": "mensaje" }`.
- Mensajes de error de API en español.
- Validación de request en el controller/DTO; reglas de negocio en el caso de uso.
- El mapeo de errores de dominio/aplicación a HTTP se centraliza en `HandleError.go` por feature.

## Persistencia

- Las migraciones viven en `src/core/database/migrations/` y la API las aplica al arrancar; para cambiar el esquema se crea la siguiente (`0002_*.sql`), nunca se edita una ya aplicada.
- PostgreSQL/Supabase es la fuente de verdad.
- Consultas SQL explícitas con `pgx`.
- Siempre pasar `context.Context` a la capa de persistencia.
- Usar `timestamptz` para fechas de auditoría.
- UUID con `gen_random_uuid()`.
- Trigger `set_updated_at()` para mantener `updated_at`.
- `peoples` contiene los datos personales.
- `users` contiene solo autenticación.
- `users.persona_id` es `UNIQUE NOT NULL` y referencia `peoples(id) ON DELETE CASCADE`.
- El email de `users` es único case-insensitive mediante índice sobre `lower(email)`.
- Redis, cuando se implemente, solo cachea datos; la escritura y la verdad están en PostgreSQL.

## Seguridad

- Contraseñas con Argon2id.
- Nunca guardar ni devolver contraseñas en claro.
- No exponer `password_hash` en respuestas.
- JWT firmado con secreto desde variables de entorno.
- Secretos solo por variables de entorno; nunca hardcodeados ni commiteados.
- `.env` está ignorado por Git. Mantener `.env.example` actualizado.
- No registrar tokens, contraseñas ni cadenas de conexión completas.

## Configuración y despliegue

- `DATABASE_URL` es la variable principal; si no existe, se permite fallback a `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`.
- `PORT` por defecto `8080`.
- `JWT_SECRET` es obligatorio.
- `JWT_EXPIRATION` por defecto `24h`.
- Dockerfile multi-stage, binario estático y usuario no root.
- No usar `docker-compose` para desplegar.
- Pasar variables con `docker run -e` o `--env-file`.
- `.dockerignore` debe excluir `.env`, `.git`, binarios y artefactos de test/cobertura.
- La imagen no debe incluir secretos ni archivos `.env`.

## Calidad y CI

Antes de cerrar un cambio ejecutar:

```bash
gofmt -l .
go build ./...
go vet ./...
go test -race -count=1 ./...
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13 run
```

- CI tiene dos jobs: `Lint` y `Build and Test`.
- El PR debe usar `.github/pull_request_template.md`.
- No hacer commit de secretos, `.env` ni artefactos generados.
- No hacer commit ni push salvo que el usuario lo pida explícitamente.

## Cómo agregar una feature

1. Crear `domain/entities/<Entity>.go`.
2. Crear `domain/Errors.go` si hay errores propios.
3. Crear `domain/I<Feature>Repository.go` con los métodos necesarios.
4. Crear DTOs de request/response en `application/dtos/`.
5. Crear un caso de uso por operación en `application/use-cases/`.
6. Crear el adapter PostgreSQL en `infrastructure/adapters/`.
7. Crear un controller por operación en `infrastructure/controllers/`.
8. Agregar `HandleError.go` de la feature.
9. Crear `infrastructure/routes/<Feature>Routes.go`.
10. Crear `infrastructure/Dependencies.go` para el wiring.
11. Registrar la feature en `main.go`.
12. Agregar una migración nueva en `src/core/database/migrations/` y actualizar `.env.example` si aplica.
13. Ejecutar las verificaciones de calidad.

## Evitar

- Sobreingeniería: no agregar capas, interfaces, genéricos, CQRS ni abstracciones sin necesidad concreta.
- Lógica de negocio en controllers o en `main.go`.
- Acceso directo a la base de datos desde controllers o casos de uso.
- Usar Redis como fuente de verdad.
- Usar ORM.
- Dependencias invertidas: `domain` no debe conocer `infrastructure`.
- Duplicar reglas de validación entre controller y caso de uso.
- Hardcodear secretos, URLs o credenciales.
- Cambiar nombres de archivos `.go` a minúsculas, excepto `main.go`.
- Crear un archivo por método si no corresponde a un caso de uso o controller.

## Estado de referencia

- `peoples`: CRUD completo.
- `auth`: registro, login y `/me` con Argon2id + JWT.
- `security`: Argon2id y JWT implementados.
- Redis: caché pendiente.
