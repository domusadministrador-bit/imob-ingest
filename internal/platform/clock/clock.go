// Package clock é a implementação real do relógio. Cada módulo declara a sua porta
// (uma interface pequena com o que precisa) e a composição entrega um System.
package clock

import (
	"context"
	"time"
)

// System usa o relógio do sistema, sempre em UTC.
type System struct{}

// Now devolve a hora atual em UTC.
func (System) Now() time.Time { return time.Now().UTC() }

// Sleep espera d ou até o contexto ser cancelado.
func (System) Sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
