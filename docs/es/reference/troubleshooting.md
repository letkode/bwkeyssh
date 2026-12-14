[Índice](../README.md) · [Referencia](README.md) · [English](../../en/reference/troubleshooting.md)

# Problemas frecuentes

Síntomas, causas y arreglos. Empieza por [`doctor`](../maintenance/doctor.md).

| Síntoma | Causa | Arreglo |
|---|---|---|
| `Permission denied (publickey)` | La llave no está autorizada, el usuario es otro o está activa otra cuenta. | [`host authorize`](../hosts/authorize.md); activa la cuenta correcta. |
| `Too many authentication failures` | El cliente ofrece todas las llaves. | [`host add --key`](../hosts/add.md) o [`connect`](../hosts/connect.md). |
| `agent refused operation` | La app está bloqueada o no aprobaste el uso de la llave (la ventana puede quedar detrás). | Desbloquea y autoriza. Si persiste: `ssh.pubkey_unbound = true` y repite `host add`. |
| `Load key "...pub": invalid format` | Aparece junto a otro fallo, cuando el agente no firmó. | Arregla el error anterior. |
| `No provider available` (JetBrains) | El cliente no lee un `.pub`. | `host add --agent`. |
| `ETIMEDOUT` al usar `bw` a mano | Tiempo de espera corto de Node. | `bwkeyssh` ya lo evita; a mano usa `NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`. |
| `clave de configuración desconocida` tras volver a una versión anterior | Las versiones previas a 0.4.0 no conocen los perfiles. | Actualiza, o quita los perfiles antes. |
