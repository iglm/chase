package web

// Concurrencia con criterio (fortalecimiento de goroutines,
// 2026-12-19, orden de Lucas): la cuadrilla trabaja en paralelo
// solo donde hay espera de red y ninguna pieza pisa a otra.
//
// Búsqueda escalonada (hedged): el primer motor sale ya; si en
// HedgeDelay no respondió, sale el siguiente EN PARALELO y gana
// el primero con resultados buenos; el resto se cancela. Límite
// de gasto: un motor PAGO (brave/tavily) jamás se lanza por
// impaciencia, solo cuando los anteriores ya terminaron vacío o
// en error, igual que en la fila de antes. Entre motores gratis
// (searxng propio, duckduckgo, bing, wikipedia) el escalonado
// no quema cuota ni tokens: solo ahorra la espera.

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// HedgeDelay es la espera antes de lanzar el siguiente motor
// gratis en paralelo. Cero = valor por defecto (400 ms);
// negativo = apagado, fila clásica.
func (c *Client) hedgeDelay() time.Duration {
	if c.HedgeDelay < 0 {
		return 0
	}
	if c.HedgeDelay == 0 {
		return 400 * time.Millisecond
	}
	return c.HedgeDelay
}

func paidProvider(p string) bool { return p == "brave" || p == "tavily" }

type searchOutcome struct {
	idx      int
	provider string
	res      []Result
	err      error
}

func (c *Client) runProvider(ctx context.Context, p, query string) ([]Result, error) {
	var res []Result
	var err error
	switch p {
	case "searxng":
		res, err = c.searchSearXNG(ctx, query)
	case "brave":
		res, err = c.searchBrave(ctx, query)
	case "tavily":
		res, err = c.searchTavily(ctx, query)
	case "duckduckgo":
		res, err = c.searchDuckDuckGo(ctx, query)
	case "bing":
		res, err = c.searchBing(ctx, query)
	case "wikipedia":
		res, err = c.searchWikipedia(ctx, query)
	}
	var clean []Result
	for _, r := range res {
		if u, perr := url.Parse(r.URL); perr == nil && u.Host != "" &&
			(u.Scheme == "http" || u.Scheme == "https") {
			clean = append(clean, r)
		}
	}
	return clean, err
}

// searchHedged es el corazón escalonado. Devuelve resultados,
// motor ganador, intentos en orden de cadena y error agregado.
func (c *Client) searchHedged(ctx context.Context, query string) ([]Result, string, []SearchAttempt, error) {
	providers := c.SearchProviders()
	if len(providers) == 0 {
		return nil, "", nil, fmt.Errorf("búsqueda falló (sin motores disponibles)")
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	outcomes := make(chan searchOutcome, len(providers))
	launched := 0
	finished := 0
	byIdx := map[int]searchOutcome{}
	var winner *searchOutcome

	launch := func(idx int) {
		launched++
		go func() {
			// Un pánico en el transporte de un motor no tumba el
			// proceso: se declara como intento fallido (integrador
			// 0.44, límite declarado por el Frente A).
			defer func() {
				if r := recover(); r != nil {
					outcomes <- searchOutcome{idx: idx, provider: providers[idx], err: fmt.Errorf("pánico del motor contenido: %v", r)}
				}
			}()
			res, err := c.runProvider(ctx, providers[idx], query)
			outcomes <- searchOutcome{idx: idx, provider: providers[idx], res: res, err: err}
		}()
	}
	launch(0)
	next := 1
	delay := c.hedgeDelay()
	var timer *time.Timer
	var timerC <-chan time.Time
	arm := func() {
		if timer != nil {
			timer.Stop()
		}
		timer, timerC = nil, nil
		// Solo se escala por impaciencia hacia un motor gratis.
		if delay > 0 && next < len(providers) && !paidProvider(providers[next]) && finished < launched {
			timer = time.NewTimer(delay)
			timerC = timer.C
		}
	}
	arm()

	for finished < len(providers) {
		if winner != nil {
			break
		}
		// Si nadie está en vuelo y queda cadena, sale el siguiente
		// ya (incluido un pago: los anteriores ya fallaron).
		if finished == launched && next < len(providers) {
			launch(next)
			next++
			arm()
			continue
		}
		if finished == launched && next >= len(providers) {
			break
		}
		select {
		case o := <-outcomes:
			finished++
			byIdx[o.idx] = o
			if o.err == nil && len(o.res) > 0 {
				oc := o
				winner = &oc
			} else {
				arm()
			}
		case <-timerC:
			if next < len(providers) {
				launch(next)
				next++
			}
			arm()
		case <-ctx.Done():
			// Plazo global: se recoge lo que haya y se cierra.
			goto collect
		}
	}
collect:
	if timer != nil {
		timer.Stop()
	}
	cancel() // el resto de la cuadrilla se detiene ya
	// Recoger cancelados con tope corto: el registro de intentos
	// queda honesto sin colgar la respuesta por un motor sordo.
	if winner != nil && finished < launched {
		deadline := time.NewTimer(250 * time.Millisecond)
		for finished < launched {
			select {
			case o := <-outcomes:
				finished++
				if _, ok := byIdx[o.idx]; !ok {
					byIdx[o.idx] = o
				}
			case <-deadline.C:
				goto build
			}
		}
		deadline.Stop()
	}
build:
	idxs := make([]int, 0, len(byIdx))
	for i := range byIdx {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	var attempts []SearchAttempt
	var errs []string
	for _, i := range idxs {
		o := byIdx[i]
		attempt := SearchAttempt{Provider: o.provider, Query: query, Results: len(o.res)}
		if o.err != nil {
			attempt.Results = 0
			if winner != nil && o.idx != winner.idx {
				attempt.Err = "cancelado: otro motor respondió primero"
			} else {
				attempt.Err = o.err.Error()
			}
		}
		attempts = append(attempts, attempt)
		if winner == nil {
			if o.err != nil {
				errs = append(errs, o.provider+": "+o.err.Error())
			} else {
				errs = append(errs, o.provider+": sin resultados")
			}
		}
	}
	if winner != nil {
		res := winner.res
		if c.MaxResults > 0 && len(res) > c.MaxResults {
			res = res[:c.MaxResults]
		}
		return res, winner.provider, attempts, nil
	}
	if len(errs) == 0 {
		errs = append(errs, "sin motores disponibles")
	}
	return nil, "", attempts, fmt.Errorf("búsqueda falló (%s)", strings.Join(errs, "; "))
}

// FetchMany lee varias páginas en paralelo con límite de
// concurrencia y cortesía por dominio: máximo una petición en
// vuelo por host, máximo 4 hosts a la vez (o el límite pedido).
// El orden de salida es el de entrada; cada página trae su error.
type FetchOutcome struct {
	URL  string
	Page Page
	Err  error
}

func (c *Client) FetchMany(ctx context.Context, urls []string, limit int) []FetchOutcome {
	out := make([]FetchOutcome, len(urls))
	if limit <= 0 || limit > 8 {
		limit = 4
	}
	// Pool fijo con despacho por dominio (auditoría de goroutines
	// 2026-12-19): antes se lanzaba una goroutine por URL
	// esperando en semáforos; con lotes grandes eso crea pilas
	// sin acotar en un celular humilde. Ahora solo existen
	// `limit` trabajadores, el despachador nunca entrega dos
	// trabajos del mismo dominio a la vez (cortesía de una
	// petición en vuelo por host) y un dominio lento no secuestra
	// a los demás trabajadores.
	hosts := make([]string, len(urls))
	for i, raw := range urls {
		if u, err := url.Parse(raw); err == nil {
			hosts[i] = u.Host
		}
	}
	type job struct{ i int }
	jobs := make(chan job)
	done := make(chan int, limit)
	var wg sync.WaitGroup
	workers := limit
	if workers > len(urls) {
		workers = len(urls)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				raw := urls[j.i]
				if ctx.Err() != nil {
					out[j.i] = FetchOutcome{URL: raw, Err: ctx.Err()}
				} else {
					page, err := c.Fetch(ctx, raw)
					out[j.i] = FetchOutcome{URL: raw, Page: page, Err: err}
				}
				done <- j.i
			}
		}()
	}
	pending := make([]int, len(urls))
	for i := range urls {
		pending[i] = i
	}
	busyHost := map[string]bool{}
	running := 0
	for len(pending) > 0 || running > 0 {
		// Despachar todo lo despachable: trabajador libre y
		// dominio libre.
		dispatched := false
		if running < workers {
			for pi, i := range pending {
				if !busyHost[hosts[i]] {
					pending = append(pending[:pi], pending[pi+1:]...)
					busyHost[hosts[i]] = true
					running++
					jobs <- job{i}
					dispatched = true
					break
				}
			}
		}
		if dispatched {
			continue
		}
		if running == 0 {
			break // no debería pasar; nunca colgar la respuesta
		}
		i := <-done
		running--
		delete(busyHost, hosts[i])
	}
	close(jobs)
	wg.Wait()
	return out
}
