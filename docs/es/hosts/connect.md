[Índice](../README.md) · [Hosts](README.md) · [English](../../en/hosts/connect.md)

# connect: conectar

Ejecuta `ssh` ofreciendo solo una llave del agente.

```bash
bwkeyssh connect [-i <llave>] <destino> [opciones de ssh...]
```

Evita `Too many authentication failures` cuando el agente tiene muchas llaves. Sin `-i` usa la llave del host, o la llave por defecto. Lo demás pasa tal cual a `ssh`, y el código de salida es el de `ssh`.

## Ejemplos

```bash
bwkeyssh connect web
bwkeyssh connect deploy@servidor.example.com
bwkeyssh connect -i web-server ubuntu@prod.example.com -p 2222
bwkeyssh connect web -L 8080:localhost:80
```

`setup` define el atajo `sshb`: `sshb web`.

## Con varias cuentas

El agente solo ofrece las llaves de la **cuenta activa** en la app. Si no es la del host:

```text
AVISO: el agente no ofrece la llave trabajo. Es del perfil empresa-a: activa y desbloquea esa cuenta
       en la app de Bitwarden (la app solo sirve las llaves de la cuenta activa).
```

Las sesiones ya abiertas no se cortan al cambiar de cuenta.
