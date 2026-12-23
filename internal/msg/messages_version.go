package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"version.shows_the_name_the_version": "Shows the name, the version and the commit",
	})
	register(i18n.Es, map[string]string{
		"version.shows_the_name_the_version": "Muestra el nombre, la versión y el commit",
	})
}
