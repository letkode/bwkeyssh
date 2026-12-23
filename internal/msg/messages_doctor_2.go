package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"doctor.reinstall_bw":     "reinstall bw",
		"doctor.unlock_bitwarden": "unlock Bitwarden",
		"doctor.update_bw":        "update bw",
	})
	register(i18n.Es, map[string]string{
		"doctor.reinstall_bw":     "reinstala bw",
		"doctor.unlock_bitwarden": "desbloquea Bitwarden",
		"doctor.update_bw":        "actualiza bw",
	})
}
