package agent

import (
	"context"
	"sort"
)

// Handler is the minimal composable unit for routing messages in the
// agent kernel. Domains can migrate incrementally from monolithic
// switch blocks into standalone Handler implementations without
// changing callers or channel code.
type Handler interface {
	Name() string
	Match(msg string) (score int, ok bool)
	Run(ctx context.Context, msg string) (Reply, bool, error)
}

// HandlerRegistry keeps registered handlers ordered deterministically
// by highest match score, breaking ties by registration name.
type HandlerRegistry struct {
	handlers []Handler
}

// NewHandlerRegistry creates a registry with optional initial handlers.
func NewHandlerRegistry(hs ...Handler) *HandlerRegistry {
	r := &HandlerRegistry{}
	for _, h := range hs {
		r.Register(h)
	}
	return r
}

// Register appends a non-nil handler to the registry.
func (r *HandlerRegistry) Register(h Handler) {
	if h == nil {
		return
	}
	r.handlers = append(r.handlers, h)
}

// Dispatch evaluates matching handlers from highest score to lowest
// and returns the first handled reply.
func (r *HandlerRegistry) Dispatch(ctx context.Context, msg string) (Reply, string, bool, error) {
	if r == nil || len(r.handlers) == 0 {
		return Reply{}, "", false, nil
	}
	type candidate struct {
		h     Handler
		score int
	}
	var cands []candidate
	for _, h := range r.handlers {
		if score, ok := h.Match(msg); ok {
			cands = append(cands, candidate{h: h, score: score})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].h.Name() < cands[j].h.Name()
	})
	for _, c := range cands {
		rep, handled, err := c.h.Run(ctx, msg)
		if err != nil {
			return Reply{}, c.h.Name(), false, err
		}
		if handled {
			return rep, c.h.Name(), true, nil
		}
	}
	return Reply{}, "", false, nil
}
