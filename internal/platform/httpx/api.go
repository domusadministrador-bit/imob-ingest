// Package httpx reúne as peças HTTP comuns: a API huma, o servidor com encerramento
// limpo e os middlewares.
package httpx

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// Prefix é o prefixo de todas as rotas da API JSON.
const Prefix = "/api/v1"

// APIVersion é a versão do contrato publicada no OpenAPI.
const APIVersion = "0.2.0"

// TokenSecurity marca no OpenAPI as rotas que exigem o token de serviço (API_TOKEN).
var TokenSecurity = []map[string][]string{{"token": {}}}

// APIOptions ajusta a API.
type APIOptions struct {
	// Docs liga a página de documentação interativa em /api/v1/docs. Ela carrega
	// scripts de terceiros, então só fica ligada em desenvolvimento.
	Docs bool
}

// NewAPI monta a API huma sobre o mux e devolve o grupo /api/v1, onde os módulos
// registram suas rotas. O OpenAPI fica em /api/v1/openapi.json.
//
// Os erros seguem a RFC 9457 (formato padrão do huma).
func NewAPI(mux *http.ServeMux, opts APIOptions) (root huma.API, v1 huma.API) {
	cfg := huma.DefaultConfig("Imob API", APIVersion)
	cfg.Info.Description = "API de dados do Imob: imóveis à venda pela Caixa, com fonte e data em cada informação. " +
		"Só leitura. A plataforma só informa: não vende, não intermedeia e não tem vínculo com a Caixa."
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"token": {Type: "http", Scheme: "bearer", Description: "Token de serviço (API_TOKEN), mandado como Authorization: Bearer"},
	}
	cfg.OpenAPIPath = Prefix + "/openapi"
	cfg.SchemasPath = Prefix + "/schemas"
	cfg.DocsPath = ""
	if opts.Docs {
		cfg.DocsPath = Prefix + "/docs"
	}
	// Sem o campo "$schema" e o cabeçalho Link em cada resposta: o contrato fica mais
	// limpo e o cliente TypeScript não precisa ignorá-los.
	cfg.CreateHooks = nil

	root = humago.New(mux, cfg)
	return root, huma.NewGroup(root, Prefix)
}
