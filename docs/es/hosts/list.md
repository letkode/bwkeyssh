[Índice](../README.md) · [Hosts](README.md) · [English](../../en/hosts/list.md)

# host list: listar hosts

Muestra los hosts administrados.

```bash
bwkeyssh host list [--target windows|local|both] [--json]
```

```text
$ bwkeyssh host list
ALIAS  SERVIDOR          USUARIO  PUERTO  LLAVE       DESTINO
web    web.example.com   deploy   2222    web-server  local
prod   prod.example.com  ubuntu   22      prod        local
```

Con perfiles aparece la columna `PERFIL`; con `--profile`, solo ese. `LLAVE` dice `agente` en los hosts creados con `--agent`.
