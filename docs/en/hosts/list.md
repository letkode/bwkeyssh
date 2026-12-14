[Index](../README.md) · [Hosts](README.md) · [Español](../../es/hosts/list.md)

# host list: list hosts

Shows the managed hosts.

```bash
bwkeyssh host list [--target windows|local|both] [--json]
```

```text
$ bwkeyssh host list
ALIAS  SERVIDOR          USUARIO  PUERTO  LLAVE       DESTINO
web    web.example.com   deploy   2222    web-server  local
prod   prod.example.com  ubuntu   22      prod        local
```

With profiles there is a `PERFIL` column; with `--profile`, only that one. `LLAVE` says `agente` for hosts created with `--agent`.
