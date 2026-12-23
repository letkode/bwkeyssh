package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_authorize.authorize_by_hand_s": "authorize by hand: %s",
		"host_authorize.port_s":              " (port %s)",
		"host_authorize.s_host_authorize_production_s": `  %s host authorize production
  %s host authorize production --with id_ed25519`,
	})
	register(i18n.Es, map[string]string{
		"host_authorize.authorize_by_hand_s": "autoriza a mano: %s",
		"host_authorize.port_s":              " (puerto %s)",
		"host_authorize.s_host_authorize_production_s": `  %s host authorize produccion
  %s host authorize produccion --with id_ed25519`,
	})
}
