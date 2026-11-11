package good

import "context"

type Clock interface{ Now() }

func Run(ctx context.Context, c Clock) { c.Now() }
