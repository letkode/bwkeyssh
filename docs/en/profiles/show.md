[Index](../README.md) · [Profiles (several accounts)](README.md) · [Español](../../es/profiles/show.md)

# profile show: see a profile

Shows its settings, where it keeps its data and the session status.

```bash
bwkeyssh profile show <name>
```

```text
$ bwkeyssh profile show company-a
Perfil             company-a
Servidor           https://vault.company-a.example
Alcance            personal
Organización       -
Colección          -
Prefijo            "SSH - "
Llave por defecto  web-server
Datos de bw        /home/ana/.config/bwkeyssh/profiles/company-a/bw
Sesión de bw       locked
```
