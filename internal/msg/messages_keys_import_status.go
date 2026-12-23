package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_import.status_imported":  "IMPORTED",
		"keys_import.status_would_be":  "WOULD IMPORT",
		"keys_import.status_exists":    "ALREADY EXISTS",
		"keys_import.status_duplicate": "DUPLICATE",
		"keys_import.status_skipped":   "SKIPPED",
		"keys_import.status_failed":    "FAILED",
	})
	register(i18n.Es, map[string]string{
		"keys_import.status_imported":  "IMPORTADA",
		"keys_import.status_would_be":  "IMPORTARÍA",
		"keys_import.status_exists":    "YA EXISTE",
		"keys_import.status_duplicate": "DUPLICADA",
		"keys_import.status_skipped":   "OMITIDA",
		"keys_import.status_failed":    "FALLÓ",
	})
}
