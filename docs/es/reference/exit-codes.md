[Índice](../README.md) · [Referencia](README.md) · [English](../../en/reference/exit-codes.md)

# Códigos de salida

Para usar `bwkeyssh` en scripts.

| Código | Significado |
|---|---|
| 0 | Correcto |
| 1 | Error general |
| 2 | Uso incorrecto, o falta un dato sin terminal |
| 3 | Bitwarden bloqueado o sin sesión |
| 4 | Agente SSH no disponible |

```bash
bwkeyssh doctor >/dev/null || echo "revisar: código $?"
```

`connect` devuelve el código de `ssh`.
