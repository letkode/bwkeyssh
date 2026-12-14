[Índice](../README.md) · [Llaves](README.md) · [English](../../en/keys/list.md)

# keys list: listar llaves

Muestra las llaves SSH guardadas en Bitwarden.

```bash
bwkeyssh keys list [--scope personal|org|all] [--json]
```

Sincroniza antes; si no puede, avisa y usa los datos locales. Pide la contraseña maestra si no hay una sesión válida.

## Opciones

| Opción | Efecto |
|---|---|
| `--scope` | Qué llaves ver (por defecto `bitwarden.scope`). |
| `--json` | Salida en JSON. |

## Ejemplos

```text
$ bwkeyssh keys list
NOMBRE      TIPO     HUELLA                                              ALCANCE
id_ed25519  ed25519  SHA256:50Tnnkp/mx6KRyedobGQ6c6Wcohj9+iNfxxVvVo2DO0  personal
web-server  rsa      SHA256:3GtCwE44+rceJzahsfa11luehib5Iu/2MWEORGGZKaA  personal
```

```bash
bwkeyssh keys list --scope all --json
bwkeyssh --profile empresa-a keys list      # las de otra cuenta
```

Siguiente: [escribir sus `.pub`](pub.md).
