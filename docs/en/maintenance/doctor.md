[Index](../README.md) · [Maintenance](README.md) · [Español](../../es/maintenance/doctor.md)

# doctor: diagnose

Checks the installation **without changing anything** and says how to fix each problem.

```bash
bwkeyssh doctor [--json]
```

Checks `bw` and its session, the agent and its keys, the bridge (WSL), the shell profile, the `Include`, the `.pub` files, the profiles and whether there are **private keys on disk**.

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

Exits with `4` when there is no agent and `1` on other errors. See also [troubleshooting](../reference/troubleshooting.md).
