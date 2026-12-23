package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys.lists_generates_pub_files_imports": "Lists, generates .pub files, imports and exports Bitwarden SSH keys",
		"keys.lists_the_ssh_keys_saved":          "Lists the SSH keys saved in Bitwarden",
		"keys.lists_the_ssh_keys_ssh": `Lists the SSH keys (SSH key items) of the vault: name without prefix, type,
fingerprint and scope. It syncs first; if it cannot, it warns and uses the local data.`,
		"keys.personal_org_or_all_default": "personal, org or all (default: bitwarden.scope)",
		"keys.rename_one_of_them_in":       "rename one of them in Bitwarden",
		"keys.there_are_d_keys_called":     "there are %d keys called %q in Bitwarden",
		"keys.there_are_no_ssh_keys": `There are no SSH keys in Bitwarden (scope: %s).
`,
		"keys.there_is_no_key_called": "there is no key called %q in Bitwarden",
	})
	register(i18n.Es, map[string]string{
		"keys.lists_generates_pub_files_imports": "Lista, genera .pub, importa y exporta llaves SSH de Bitwarden",
		"keys.lists_the_ssh_keys_saved":          "Lista las llaves SSH guardadas en Bitwarden",
		"keys.lists_the_ssh_keys_ssh": `Lista las llaves SSH (elementos de tipo llave SSH) de la bóveda: nombre sin prefijo, tipo,
huella y alcance. Sincroniza antes; si no puede, avisa y usa los datos locales.`,
		"keys.personal_org_or_all_default": "personal, org o all (por defecto: bitwarden.scope)",
		"keys.rename_one_of_them_in":       "renombra una de ellas en Bitwarden",
		"keys.there_are_d_keys_called":     "hay %d llaves llamadas %q en Bitwarden",
		"keys.there_are_no_ssh_keys": `No hay llaves SSH en Bitwarden (alcance: %s).
`,
		"keys.there_is_no_key_called": "no hay una llave llamada %q en Bitwarden",
	})
}
