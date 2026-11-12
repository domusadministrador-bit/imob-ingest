package search

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// Keyset é a posição depois da qual a próxima página começa.
type Keyset struct {
	Date     *time.Time // SortRecent
	Price    *int64     // SortPrice
	Discount *int32     // SortDiscount
	ID       string
}

type cursorJSON struct {
	Sort     Sort   `json:"s"`
	Date     string `json:"d,omitempty"`
	Price    *int64 `json:"p,omitempty"`
	Discount *int32 `json:"x,omitempty"`
	ID       string `json:"i"`
}

// encodeCursor monta o cursor opaco da próxima página a partir do último item.
func encodeCursor(sort Sort, last Row) string {
	c := cursorJSON{Sort: sort, ID: last.ID}
	switch sort {
	case SortPrice:
		c.Price = &last.PriceCents
	case SortDiscount:
		c.Discount = &last.DiscountBP
	default:
		c.Date = last.FirstSeenOn.Format(time.DateOnly)
	}
	raw, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// decodeCursor lê o cursor. Cursor de outra ordenação ou ilegível é recusado.
func decodeCursor(s string, sort Sort) (*Keyset, error) {
	if s == "" {
		return nil, nil
	}
	invalid := &FilterError{"cursor", "cursor inválido; recomece pela primeira página"}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, invalid
	}
	var c cursorJSON
	if json.Unmarshal(raw, &c) != nil || c.Sort != sort || c.ID == "" {
		return nil, invalid
	}
	k := &Keyset{ID: c.ID, Price: c.Price, Discount: c.Discount}
	switch sort {
	case SortPrice:
		if c.Price == nil {
			return nil, invalid
		}
	case SortDiscount:
		if c.Discount == nil {
			return nil, invalid
		}
	default:
		d, err := time.Parse(time.DateOnly, c.Date)
		if err != nil {
			return nil, invalid
		}
		k.Date = &d
	}
	return k, nil
}
