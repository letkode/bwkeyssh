package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_pub.no_changes_s": `NO CHANGES   %s
`,
		"keys_pub.pub_names": "pub [names...]",
		"keys_pub.s_keys_pub_my_server": `  %s keys pub my-server
  %s keys pub -a
  %s keys pub id_ed25519 -d ./pubs`,
		"keys_pub.written_s": `WRITTEN      %s
`,
	})
	register(i18n.Es, map[string]string{
		"keys_pub.no_changes_s": `SIN CAMBIOS  %s
`,
		"keys_pub.pub_names": "pub [nombres...]",
		"keys_pub.s_keys_pub_my_server": `  %s keys pub mi-servidor
  %s keys pub -a
  %s keys pub id_ed25519 -d ./pubs`,
		"keys_pub.written_s": `ESCRITA      %s
`,
	})
}
