[Índice](../README.md) · [Hosts](README.md) · [English](../../en/hosts/add.md)

# host add: agregar un host

Crea o actualiza un bloque `Host` para conectar con `ssh <alias>`.

```bash
bwkeyssh host add [alias] [host] [usuario] [puerto] [opciones]
```

Lo que falte se pregunta. Se escribe en `~/.ssh/bwkeyssh/hosts.conf`; tu `~/.ssh/config` solo gana un bloque `Include` marcado, con respaldo.

## Cómo elegir la llave

| Opción | Resultado |
|---|---|
| `--key <nombre>` | Usa esa llave. |
| (nada) | La llave por defecto; avisa de que da acceso a todo lo que la acepte. |
| `--new-key` | Crea en Bitwarden una llave Ed25519 con el nombre del alias. |
| `--agent` | Sin `IdentityFile`, solo para clientes que no aceptan un `.pub`. |

Otras opciones: `--target windows|local|both` (WSL), `--multiplex` (reutiliza la conexión abierta; no en Windows), `--org` y `--collection` (para la llave nueva).

## Ejemplos

```bash
bwkeyssh keys pub web-server
bwkeyssh host add web web.example.com deploy 2222 --key web-server
```

```text
INCLUDE      /home/ana/.ssh/config
AÑADIDO      /home/ana/.ssh/bwkeyssh/hosts.conf (web, local)

Siguiente paso: autoriza la llave en el servidor, con una llave que ya tenga acceso:
  bwkeyssh host authorize web
o, a mano:
  ssh-copy-id -i ~/.ssh/web-server.pub -p 2222 deploy@web.example.com
```

Con una llave nueva solo para ese servidor (recomendado en producción):

```text
$ bwkeyssh host add prod prod.example.com ubuntu --new-key
CREADA       llave prod en Bitwarden (SHA256:pYshBN4X7LwUM1e9grIokCFNzQh79ExejgOf55sO7s0)
ESCRITA      /home/ana/.ssh/prod.pub
AÑADIDO      /home/ana/.ssh/bwkeyssh/hosts.conf (prod, local)
```

Siguiente: [autorizar la llave en el servidor](authorize.md).

## Detalles

- **WSL:** `--target both` es lo normal con llave (escribe en WSL y en Windows); con `--agent`, `windows`.
- **`--multiplex`:** las conexiones nuevas reutilizan la abierta, sin volver a autenticar, hasta 10 minutos después de cerrar la última.
- **Sin terminal:** el alias y el servidor son obligatorios.
- **`agent refused operation`:** prueba `ssh.pubkey_unbound = true` y repite el comando (rompe JetBrains Gateway).
- Repetir el comando con los mismos datos no cambia nada.
