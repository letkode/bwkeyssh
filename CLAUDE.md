# CLAUDE.md

Instrucciones para Claude Code en este repositorio.

## Qué es este proyecto

CLI en Go (`bwkeyssh`) para usar Bitwarden como gestor y agente de llaves SSH en Windows, WSL, Linux y macOS, sin llaves privadas en el disco. **El plan completo está en `PLAN.md`: léelo antes de cualquier tarea.**

## Cómo trabajar

- Trabaja según `PLAN.md`, **una fase a la vez** y en el orden de las tareas.
- Al terminar una tarea: pruebas, vet, lint y vulncheck en verde, y marca su casilla en `PLAN.md`.
- Cada tarea actualiza `README.md` (si cambia instalación, configuración o uso) y agrega su entrada en `CHANGELOG.md` bajo `[Unreleased]`. Al publicar un tag, esa sección pasa a la versión con su fecha.
- **Al terminar una fase, detente** y entrega un resumen. No empieces la siguiente sin aprobación.
- Si necesitas cambiar el alcance, una restricción o una decisión del plan, **pregunta primero**.
- Lo que descubras que contradiga el plan va en `PLAN.md` → sección 12, con evidencia.

## Comandos

```bash
make build        # compila ./bin/bwkeyssh (y bwkeyssh.exe con GOOS=windows)
make test         # go test ./...
make lint         # golangci-lint run
make vuln         # govulncheck ./...
make testdata     # regenera testdata/keys (requiere ssh-keygen y puttygen)
make docker T="test lint vuln"   # lo mismo dentro del contenedor de desarrollo (el host no tiene Go)
```

Antes de dar una tarea por terminada: `make test lint vuln`.

## Reglas que no se rompen

1. **Nunca escribas una llave privada en disco** fuera de `keys export`. Conversiones en memoria; limpia los buffers (`clear(b)`).
2. **Nunca pases passphrases ni `BW_SESSION` como argumentos** de procesos. Usa variables de entorno del proceso hijo o stdin.
3. **Nunca registres** contenido de llaves, passphrases ni la sesión. Nombres y huellas, sí.
4. **El nombre `bwkeyssh` solo aparece** en `go.mod`, `internal/buildinfo`, `cmd/bwkeyssh/`, `.goreleaser.yaml` y los workflows. En el resto, usa `buildinfo.Name`. `TestNoHardcodedName` lo verifica.
5. **Sin dependencias de sistema** en tiempo de ejecución salvo `bw` y `ssh`. Nada de `jq`, `puttygen`, `python`, `socat`, `npiperelay` ni `ssh-keygen`.
6. **Las pruebas no usan red ni el `bw` real.** Usa `vault/fake` o el `fakebw` de `internal/vault/testdata`. Archivos con `t.TempDir()`.
7. **Todo cambio a archivos del usuario** deja respaldo `.bak-<fecha>` y es idempotente (bloques con marcas `# >>> <name> >>>` / `# <<< <name> <<<`).
8. **Sin terminal o con `--no-input`**, nunca esperes entrada: falla con un error que indique el flag faltante.

## Convenciones

- Mensajes al usuario en **inglés y español**: cada texto vive en una tabla de `internal/msg` (`msg.T("clave")`, con `en` y `es`) y
  el idioma sale de `BWKEYSSH_LANG`, luego de `[ui] language` del `config.toml`, luego del sistema, y si no, inglés. Un texto nuevo
  lleva sus dos versiones (`internal/msg/messages_*.go`); `TestEveryKeyUsedInTheCodeExists`, la paridad de las tablas y
  `TestNoSpanishLeftInEnglishRun` fallan si falta una. No se traducen: comandos, opciones, claves TOML, códigos de salida, JSON,
  ni lo que escriben `bw`, `ssh` o Go. Las pruebas del paquete `cli` fijan el idioma en español (`BWKEYSSH_LANG=es`).
  Identificadores, comentarios y commits en **inglés**.
- Errores: `fmt.Errorf("context: %w", err)`; errores para el usuario con `ui.UserError{Msg, Hint}`.
- Códigos de salida: 0 ok, 1 error, 2 uso incorrecto, 3 Bitwarden bloqueado o sin sesión, 4 agente no disponible.
- Imports: un bloque para la biblioteca estándar y un solo bloque ordenado para todo lo demás (terceros y propios juntos).
- El módulo es `go.letkode.cl/bwkeyssh`. Actualización, firma de releases, `buildinfo` y el informe de `doctor` vienen de
  `go.letkode.cl/cli-kit`; aquí solo queda lo propio (`internal/update`: llave pública y descarga del CLI de Bitwarden).
- Pruebas por tabla de casos. Las pruebas que dependen de `ssh-keygen`, `puttygen` o de una plataforma concreta se saltan con `t.Skip` si no aplica.
- Commits con Conventional Commits (`feat(keys): add PPK v3 writer`), al menos uno por tarea.
- Código específico de un sistema en archivos con build tags (`_windows.go`, `_linux.go`, `_darwin.go`) dentro de `internal/platform` o `internal/agent`.

## Contexto que conviene recordar

La sección 10 de `PLAN.md` resume lo aprendido con la versión bash: el servicio `ssh-agent` de Windows, la red de `bw` en WSL (`NODE_OPTIONS`), la deduplicación que exige `sync`, el límite de 6 intentos, y las particularidades de JetBrains Gateway. Respétalas aunque parezcan detalles.
