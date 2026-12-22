package binance

// Registro durable de efectos para órdenes reales (Frente B):
// Binance ofrece clave nativa (newClientOrderId /
// listClientOrderId) y sonda autoritativa de solo lectura
// (GET /api/v3/order?origClientOrderId, GET /api/v3/orderList),
// así que una orden cuyo desenlace se pierde (timeout tras
// enviar) se resuelve sondeando, nunca re-enviando a ciegas: la
// misma clave nativa hace que incluso un re-despacho tras
// ausencia autoritativa no duplique la orden en el destino.

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// ventanaConsistenciaBinance: tras este plazo, un -2013
// («order does not exist») de la sonda es negativo autoritativo.
const ventanaConsistenciaBinance = 30 * time.Second

// clasificarErrorBinance: HTTP 4xx = rechazo definitivo, la orden
// no se colocó; 5xx/red = ambiguo, pudo colocarse.
func clasificarErrorBinance(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	for _, codigo := range []string{"HTTP 400", "HTTP 401", "HTTP 403", "HTTP 404", "HTTP 418", "HTTP 429"} {
		if strings.Contains(msg, "Binance "+codigo) {
			return efectos.Definitivo(err)
		}
	}
	return err
}

// sondaOrden pregunta por la orden con su clave nativa.
func (c *Client) sondaOrden(symbol, clientOrderID string, captura *Order) efectos.Sonda {
	return func(ctx context.Context, _ efectos.Efecto) (efectos.SondaResultado, error) {
		params := url.Values{"symbol": {symbol}, "origClientOrderId": {clientOrderID}}
		var orden Order
		err := c.do(ctx, http.MethodGet, "/api/v3/order", params, true, &orden)
		if err != nil {
			if strings.Contains(err.Error(), "-2013") {
				return efectos.SondaResultado{
					Presente: false, Autitativo: true,
					Evidencia: "GET /api/v3/order origClientOrderId: -2013 no existe",
				}, nil
			}
			return efectos.SondaResultado{}, err
		}
		if captura != nil {
			*captura = orden
		}
		return efectos.SondaResultado{
			Presente: true, Autitativo: true,
			Evidencia: fmt.Sprintf("GET /api/v3/order: orden %d estado %s", orden.OrderID, orden.Status),
		}, nil
	}
}

// sondaOCO pregunta por la lista OCO con su clave nativa.
func (c *Client) sondaOCO(listClientOrderID string, captura *OCOResult) efectos.Sonda {
	return func(ctx context.Context, _ efectos.Efecto) (efectos.SondaResultado, error) {
		params := url.Values{"origClientOrderId": {listClientOrderID}}
		var lista OCOResult
		err := c.do(ctx, http.MethodGet, "/api/v3/orderList", params, true, &lista)
		if err != nil {
			if strings.Contains(err.Error(), "-2013") {
				return efectos.SondaResultado{
					Presente: false, Autitativo: true,
					Evidencia: "GET /api/v3/orderList origClientOrderId: -2013 no existe",
				}, nil
			}
			return efectos.SondaResultado{}, err
		}
		if captura != nil {
			*captura = lista
		}
		return efectos.SondaResultado{
			Presente: true, Autitativo: true,
			Evidencia: fmt.Sprintf("GET /api/v3/orderList: lista %d estado %s", lista.OrderListID, lista.ListOrderStatus),
		}, nil
	}
}

// conEfectos corre fn por el WAL si hay uno por defecto; sin WAL
// (pruebas sin estado durable) corre directo, declarado.
func conEfectos(ctx context.Context, ficha efectos.Ficha, sonda efectos.Sonda, fn func() (string, error)) (efectos.Resultado, error) {
	store, err := efectos.AbrirPorDefecto()
	if err != nil {
		return efectos.Resultado{}, fmt.Errorf("binance: registro de efectos no disponible, no despacho a ciegas: %w", err)
	}
	if store == nil {
		recibo, err := fn()
		_ = recibo
		return efectos.Resultado{Ejecutado: true}, err
	}
	return store.Execute(ctx, ficha, func(_ context.Context, _ string) (string, error) {
		recibo, err := fn()
		if err != nil {
			return "", clasificarErrorBinance(err)
		}
		return recibo, nil
	}, sonda)
}

// nuevoClientOrderID genera la clave nativa estable de una orden.
func nuevoClientOrderID() string {
	return "chase-" + efectos.HashArgs(efectos.NuevoID("orden"))[:24]
}
