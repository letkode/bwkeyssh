package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"profile.bitwarden_eu_europe": "bitwarden.eu (Europe)",
		"profile.profiles_s":          "profiles: %s",
		"profile.s_profile_add_company_a_2": `  %s profile add company-a
  %s profile list
  %s --profile company-a keys list`,
		"profile.s_profile_login_company_a": "  %s profile login company-a",
		"profile.s_profile_show_company_a":  "  %s profile show company-a",
		"profile.s_profile_use_company_a": `  %s profile use company-a
  %s profile use %s`,
		"profile.unknown_s": "unknown (%s)",
	})
	register(i18n.Es, map[string]string{
		"profile.bitwarden_eu_europe": "bitwarden.eu (Europa)",
		"profile.profiles_s":          "perfiles: %s",
		"profile.s_profile_add_company_a_2": `  %s profile add empresa-a
  %s profile list
  %s --profile empresa-a keys list`,
		"profile.s_profile_login_company_a": "  %s profile login empresa-a",
		"profile.s_profile_show_company_a":  "  %s profile show empresa-a",
		"profile.s_profile_use_company_a": `  %s profile use empresa-a
  %s profile use %s`,
		"profile.unknown_s": "desconocido (%s)",
	})
}
