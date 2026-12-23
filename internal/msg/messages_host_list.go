package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_list.deletes_the_host_block_of": `Deletes the Host block of <alias> and the comments stuck above it; the rest of the file stays as it was
and a .bak-<date> backup is left. It does not touch the key: it stays in Bitwarden and its .pub in ~/.ssh.`,
		"host_list.lists_the_host_blocks_of": `Lists the Host blocks of %s: alias, server, user, port and the key
(or «agent» if the host has no IdentityFile). On WSL it also shows those of Windows.`,
		"host_list.lists_the_hosts_of_the":     "Lists the hosts of the managed SSH configuration",
		"host_list.on_wsl_windows_local_or":    "on WSL: windows, local or both (default both)",
		"host_list.removes_a_host_from_the":    "Removes a host from the managed SSH configuration",
		"host_list.see_the_existing_ones_with": "see the existing ones with: %s host list",
		"host_list.the_key_s_was_not": `The key %s was not touched: it stays in Bitwarden and its .pub in ~/.ssh.
`,
		"host_list.there_are_no_managed_hosts": `There are no managed hosts. Add one with: %s host add
`,
		"host_list.there_is_no_host_called": "there is no host called %q in the managed configuration",
	})
	register(i18n.Es, map[string]string{
		"host_list.deletes_the_host_block_of": `Borra el bloque Host de <alias> y los comentarios pegados encima de él; el resto del archivo queda como estaba
y se deja un respaldo .bak-<fecha>. No toca la llave: sigue en Bitwarden y su .pub en ~/.ssh.`,
		"host_list.lists_the_host_blocks_of": `Lista los bloques Host de %s: alias, servidor, usuario, puerto y la llave
(o «agente» si el host no tiene IdentityFile). En WSL muestra también los de Windows.`,
		"host_list.lists_the_hosts_of_the":     "Lista los hosts de la configuración SSH administrada",
		"host_list.on_wsl_windows_local_or":    "en WSL: windows, local o both (por defecto both)",
		"host_list.removes_a_host_from_the":    "Quita un host de la configuración SSH administrada",
		"host_list.see_the_existing_ones_with": "mira los que hay con: %s host list",
		"host_list.the_key_s_was_not": `La llave %s no se tocó: sigue en Bitwarden y su .pub en ~/.ssh.
`,
		"host_list.there_are_no_managed_hosts": `No hay hosts administrados. Agrega uno con: %s host add
`,
		"host_list.there_is_no_host_called": "no hay un host llamado %q en la configuración administrada",
	})
}
