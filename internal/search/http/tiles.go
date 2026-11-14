package searchhttp

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/platform/httpx"
	"imob/internal/search"
)

// MVTContentType é o tipo dos tiles vetoriais (Mapbox Vector Tile).
const MVTContentType = "application/vnd.mapbox-vector-tile"

type tiler interface {
	Tile(ctx context.Context, f search.Filter, z, x, y int) ([]byte, error)
}

// TilesHandler registra a rota dos tiles do mapa.
type TilesHandler struct{ svc tiler }

// NewTiles monta o adaptador.
func NewTiles(svc tiler) *TilesHandler { return &TilesHandler{svc: svc} }

type tileInput struct {
	FilterParams
	Z int `path:"z" minimum:"0" maximum:"22" doc:"Nível de zoom"`
	X int `path:"x" minimum:"0" doc:"Coluna do tile"`
	Y int `path:"y" minimum:"0" doc:"Linha do tile"`
}

type tileOutput struct {
	ContentType  string `header:"Content-Type"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}

// Register registra a rota no grupo da API.
func (h *TilesHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listings-tile", Method: http.MethodGet, Path: "/tiles/listings/{z}/{x}/{y}", Tags: []string{"mapa"},
		Summary: "Tile vetorial dos imóveis ativos (Mapbox Vector Tile), com os mesmos filtros da busca",
		Description: "Abaixo do zoom 12, camada `clusters`: imóveis somados numa grade, com a propriedade `count`. " +
			"A partir do zoom 12, camada `listings`: um ponto por imóvel, com `id`, `price_cents`, `discount_bp`, " +
			"`property_type`, `precision`, `radius_m` e `exact`. Com `exact` falso (precisão de bairro ou cidade), " +
			"mostre uma área de raio `radius_m`, nunca um ponto. Tile sem imóveis vem vazio.",
		Security: httpx.TokenSecurity,
		Responses: map[string]*huma.Response{"200": {
			Description: "Tile vetorial",
			Content:     map[string]*huma.MediaType{MVTContentType: {Schema: &huma.Schema{Type: "string", Format: "binary"}}},
		}},
		Errors: []int{http.StatusUnprocessableEntity},
	}, h.tile)
}

func (h *TilesHandler) tile(ctx context.Context, in *tileInput) (*tileOutput, error) {
	tile, err := h.svc.Tile(ctx, in.toFilter(), in.Z, in.X, in.Y)
	if err != nil {
		return nil, toHTTPError(err)
	}
	return &tileOutput{ContentType: MVTContentType, CacheControl: "public, max-age=300", Body: tile}, nil
}
