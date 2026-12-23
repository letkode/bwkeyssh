package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"config.s_config_path_s_config": `  %s config path
  %s --config ./other.toml config path`,
	})
	register(i18n.Es, map[string]string{
		"config.s_config_path_s_config": `  %s config path
  %s --config ./otra.toml config path`,
	})
}
