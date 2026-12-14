[Índice](../README.md) · [Llaves](README.md) · [English](../../en/keys/import.md)

# keys import: importar llaves

Lee llaves privadas de archivos o carpetas y crea en Bitwarden las que no existen.

```bash
bwkeyssh keys import [rutas...] [opciones]
```

Lee OpenSSH, PEM, PKCS#8 y PuTTY (PPK v2/v3). Sin rutas usa `keys.import_dir`.

## Opciones

| Opción | Efecto |
|---|---|
| `--dry-run` | Muestra qué haría, sin crear nada. |
| `--passphrase-file <archivo>` | Passphrase de las llaves cifradas (necesario sin terminal). |
| `--org`, `--collection` | Importa a una colección de organización. |
| `--remove-originals` | Borra los archivos cuya llave quedó **confirmada** en Bitwarden. |

## Ejemplo

Primero simula:

```text
$ bwkeyssh keys import old-keys --dry-run
IMPORTARÍA old-keys/id_ed25519 — como SSH - id_ed25519
OMITIDA    old-keys/id_ed25519.pub — es una llave pública
IMPORTARÍA old-keys/web-server.pem — como SSH - web-server
DUPLICADA  old-keys/web-server.ppk — de web-server

Totales: 2 IMPORTARÍA, 0 YA EXISTE, 1 DUPLICADA, 1 OMITIDA, 0 FALLÓ
(simulación: no se creó nada en Bitwarden)
```

Después importa:

```bash
bwkeyssh keys import old-keys
bwkeyssh keys import old-keys --remove-originals
```

## Cómo decide

- Sincroniza antes de crear; si no puede, se detiene.
- Compara por **huella**: la misma llave en varios formatos se agrupa y el primer archivo da el nombre.
- Se guarda como `SSH - <nombre>`, sin passphrase (la protege la bóveda).
- Repetir el comando no crea duplicados.
