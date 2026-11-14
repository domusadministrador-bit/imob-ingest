package searchhttp

import (
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	"imob/internal/search"
)

func TestTile(t *testing.T) {
	svc := newMocktiler(t)
	_, api := humatest.New(t)
	NewTiles(svc).Register(api)
	svc.EXPECT().Tile(mock.Anything, mock.MatchedBy(func(f search.Filter) bool { return f.UF == "RJ" }), 14, 6128, 9227).
		Return([]byte{0x1a, 0x02}, nil).Once()
	svc.EXPECT().Tile(mock.Anything, mock.Anything, 3, 99, 0).Return(nil, &search.FilterError{Field: "x/y", Reason: "fora"}).Once()

	resp := api.Get("/tiles/listings/14/6128/9227?uf=RJ")
	if resp.Code != http.StatusOK || resp.Header().Get("Content-Type") != MVTContentType ||
		resp.Header().Get("Cache-Control") == "" || resp.Body.Len() != 2 {
		t.Fatalf("%d %v %d bytes", resp.Code, resp.Header(), resp.Body.Len())
	}
	if resp := api.Get("/tiles/listings/3/99/0"); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("tile inválido: %d", resp.Code)
	}
}
