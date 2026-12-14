[Índice](../README.md) · [Hosts](README.md) · [English](../../en/hosts/authorize.md)

# host authorize: autorizar la llave en el servidor

Agrega la llave pública del host a `~/.ssh/authorized_keys` del servidor, como `ssh-copy-id`.

```bash
bwkeyssh host authorize <alias> [--with <llave>]
```

Entra al servidor con una llave que ya tenga acceso (`--with`, por defecto la llave por defecto) o, si no hay ninguna, `ssh` pide la contraseña. Crea la carpeta, deja los permisos correctos y no duplica la línea. Necesita el `.pub` del host ([`keys pub`](../keys/pub.md)).

## Ejemplos

```bash
bwkeyssh host authorize prod
bwkeyssh host authorize prod --with id_ed25519
```

## Con varias cuentas

La llave que ya entra al servidor suele ser de otra cuenta. `--with` la busca en todos los perfiles. **Activa en la app la cuenta que tiene esa llave** (no la del host):

```bash
# con la cuenta personal activa, autoriza la llave de un host de empresa-a
bwkeyssh host authorize trabajo --with id_ed25519
```

## Si falla

El comando muestra cómo hacerlo a mano. En Windows: muestra la llave con `Get-Content` y pégala al final de `authorized_keys`. **No la envíes por una tubería de PowerShell:** puede añadir una marca invisible y el servidor ignora la línea.
