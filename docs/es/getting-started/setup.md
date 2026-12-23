[Índice](../README.md) · [Primeros pasos](README.md) · [English](../../en/getting-started/setup.md)

# setup: preparar el equipo

Deja el equipo listo para usar el agente SSH de Bitwarden.

```bash
bwkeyssh setup [--install-missing] [--replace-legacy] [--windows-exe <ruta>]
```

## Qué hace

1. Comprueba `bw` y ofrece instalarlo si falta.
2. En Windows y WSL exige que el servicio `ssh-agent` de Windows esté deshabilitado; si no, muestra el comando.
3. En WSL instala `bwkeyssh.exe` en Windows y el **puente** como servicio de usuario.
4. Agrega al perfil del shell un bloque marcado (`SSH_AUTH_SOCK`, `NODE_OPTIONS` y la función `sshb`).
5. Asegura el `Include` de la configuración SSH y cuenta las llaves que ofrece el agente.

La primera vez, con terminal, pregunta qué idioma usar (inglés o español) y lo guarda como `ui.language`, salvo que `BWKEYSSH_LANG` o un idioma guardado ya lo digan. Ver [idioma](config.md#idioma).

Lo que falte lo ofrece y solo lo hace si respondes que sí (sin terminal, solo con `--install-missing`). Se puede repetir: solo cambia lo que falta y deja un respaldo `.bak-<fecha>`. `bw login` lo haces tú.

## Opciones

| Opción | Efecto |
|---|---|
| `--install-missing` | Instala o activa lo que falte sin preguntar. |
| `--replace-legacy` | Reemplaza la versión anterior en shell script sin preguntar. |
| `--windows-exe <ruta>` | WSL: ejecutable de Windows a instalar. |

## Ejemplos

```bash
bwkeyssh setup
bwkeyssh setup --windows-exe ~/bwkeyssh_windows_amd64.exe
```

## El puente de WSL (`bridge`)

El agente de Bitwarden vive en Windows. El puente escucha en `~/.ssh/agent.sock` y lleva cada conexión hasta allí. Lo arranca el servicio que instala `setup`; no necesitas ejecutarlo a mano. Para depurar:

```bash
bwkeyssh bridge                              # termina con Ctrl+C
SSH_AUTH_SOCK=~/.ssh/agent.sock ssh-add -l   # en otra terminal
```

## Problemas frecuentes

- **`sshb` no existe en PowerShell:** la política de ejecución es `Restricted`; `setup` ofrece cambiarla a `RemoteSigned` para tu usuario.
- **Algo no funciona después:** ejecuta [`doctor`](../maintenance/doctor.md).

## Si usabas la versión en shell script

Si encuentra el servicio `bitwarden-ssh-agent` y sus bloques, pregunta antes de deshabilitarlo y quitarlos. No borra sus archivos: para volver atrás restaura los respaldos y ejecuta `systemctl --user enable --now bitwarden-ssh-agent`. En WSL sin systemd, el puente se arranca desde el perfil del shell.
