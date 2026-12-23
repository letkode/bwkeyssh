package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys.available_s":                 "available: %s",
		"keys.name_type_fingerprint_scope": "NAME\tTYPE\tFINGERPRINT\tSCOPE",
		"keys.s_keys_list_s_keys": `  %s keys list
  %s keys pub -a
  %s keys import ~/.ssh
  %s keys export my-server -f ppk`,
	})
	register(i18n.Es, map[string]string{
		"keys.available_s":                 "disponibles: %s",
		"keys.name_type_fingerprint_scope": "NOMBRE\tTIPO\tHUELLA\tALCANCE",
		"keys.s_keys_list_s_keys": `  %s keys list
  %s keys pub -a
  %s keys import ~/.ssh
  %s keys export mi-servidor -f ppk`,
	})
}
