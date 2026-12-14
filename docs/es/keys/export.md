[Índice](../README.md) · [Llaves](README.md) · [English](../../en/keys/export.md)

# keys export: exportar una llave

Escribe la llave **privada** en un archivo, para herramientas que lo exigen.

> Es el **único** comando que deja una llave privada en el disco. Borra la copia cuando ya no la necesites.

```bash
bwkeyssh keys export [nombre] [opciones]
```

## Opciones

| Opción | Efecto |
|---|---|
| `-f`, `--format` | `openssh`, `pem` o `ppk` (PuTTY, WinSCP, FileZilla). |
| `-o`, `--output` | Carpeta de destino (por defecto la actual). |
| `--ppk-version` | 2 o 3 (por defecto 3). |
| `--passphrase-file` | Passphrase con la que se cifra. |
| `--no-passphrase` | Sin cifrar. |
| `--force` | Sobrescribe sin preguntar. |

Por defecto pide una passphrase. El archivo queda con permisos `0600`.

## Ejemplos

```text
$ bwkeyssh keys export web-server -f ppk --no-passphrase -o .
Exportada /home/ana/web-server.ppk (ppk, sin passphrase)
Recuerda borrar esta copia cuando la herramienta ya no la necesite: la llave privada no debe quedar en el disco.
```

```bash
bwkeyssh keys export web-server -f ppk -o ~/Descargas
bwkeyssh keys export web-server -f ppk --ppk-version 2 --passphrase-file ./pass.txt
```
