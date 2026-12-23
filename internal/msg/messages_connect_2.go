package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"connect.example_s_connect_user_server": "example: %s connect user@server",
		"connect.s_connect_deploy_server_example": `  %s connect deploy@server.example.com
  %s connect -i production ubuntu@prod.example.com -p 2222
  %s connect my-server -L 8080:localhost:80`,
	})
	register(i18n.Es, map[string]string{
		"connect.example_s_connect_user_server": "ejemplo: %s connect usuario@servidor",
		"connect.s_connect_deploy_server_example": `  %s connect deploy@servidor.ejemplo.com
  %s connect -i produccion ubuntu@prod.ejemplo.com -p 2222
  %s connect mi-servidor -L 8080:localhost:80`,
	})
}
