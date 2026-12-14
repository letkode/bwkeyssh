[Índice](../README.md) · [Mantenimiento](README.md) · [English](../../en/maintenance/doctor.md)

# doctor: diagnosticar

Revisa la instalación **sin cambiar nada** y dice cómo arreglar cada problema.

```bash
bwkeyssh doctor [--json]
```

Revisa `bw` y su sesión, el agente y sus llaves, el puente (WSL), el perfil del shell, el `Include`, los `.pub`, los perfiles y si hay **llaves privadas en disco**.

```text
$ bwkeyssh doctor
ERROR  no responde ningún agente (Error connecting to agent)
       Causa:   Bitwarden está cerrado o tiene el agente SSH desactivado
       Arreglo: abre Bitwarden y activa el agente SSH; bwkeyssh setup
AVISO  el perfil del shell no está configurado
       Causa:   sin NODE_OPTIONS, bw puede fallar en WSL con ETIMEDOUT o Syncing failed
       Arreglo: bwkeyssh setup
OK     está el .pub de la llave por defecto en /home/ana/.ssh
```

Sale con `4` si no hay agente y con `1` ante otro error. Ver también [problemas frecuentes](../reference/troubleshooting.md).
