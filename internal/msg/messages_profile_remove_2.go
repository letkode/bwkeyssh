package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"profile_remove.deleted_s":              "deleted: %s",
		"profile_remove.hosts_deleted_s":        "hosts deleted: %s",
		"profile_remove.s_profile_rm_company_a": "  %s profile rm company-a",
	})
	register(i18n.Es, map[string]string{
		"profile_remove.deleted_s":              "borrado: %s",
		"profile_remove.hosts_deleted_s":        "hosts borrados: %s",
		"profile_remove.s_profile_rm_company_a": "  %s profile rm empresa-a",
	})
}
