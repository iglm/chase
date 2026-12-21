package campo_test

// Paridad contra el oráculo Python stdlib (oraculo/oraculo.py ->
// oraculo/fixtures.json): cada caso sintético se recalcula con el paquete Go
// de su capacidad y se exige acuerdo a 1e-9 relativo (texto exacto).

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/iglm/chase/internal/campo/aspersion"
	"github.com/iglm/chase/internal/campo/balancehidrico"
	"github.com/iglm/chase/internal/campo/calendario"
	"github.com/iglm/chase/internal/campo/calidadagua"
	"github.com/iglm/chase/internal/campo/enmiendas"
	"github.com/iglm/chase/internal/campo/et0"
	"github.com/iglm/chase/internal/campo/fenologia"
	"github.com/iglm/chase/internal/campo/fertilizacion"
	"github.com/iglm/chase/internal/campo/finanzas"
	"github.com/iglm/chase/internal/campo/gradosdia"
	"github.com/iglm/chase/internal/campo/poblacion"
	"github.com/iglm/chase/internal/campo/recurrencias"
	"github.com/iglm/chase/internal/campo/riego"
	"github.com/iglm/chase/internal/campo/suelo"
	"github.com/iglm/chase/internal/campo/unidades"
)

type caso struct {
	Capacidad     int      `json:"capacidad"`
	Nombre        string   `json:"nombre"`
	Esperado      *float64 `json:"esperado"`
	EsperadoTexto string   `json:"esperado_texto"`
}

func TestParidadOraculoPython(t *testing.T) {
	datos, err := os.ReadFile("oraculo/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []caso
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) < 60 {
		t.Fatalf("fixtures sospechosamente cortas: %d casos", len(casos))
	}
	conteo := map[int]int{}
	for _, c := range casos {
		conteo[c.Capacidad]++
		num, texto, err := calcular(c.Nombre)
		if err != nil {
			t.Errorf("cap %d %s: %v", c.Capacidad, c.Nombre, err)
			continue
		}
		if c.Esperado != nil {
			tol := 1e-9 * math.Max(1, math.Abs(*c.Esperado))
			if math.Abs(num-*c.Esperado) > tol {
				t.Errorf("cap %d %s: Go %v, Python %v", c.Capacidad, c.Nombre, num, *c.Esperado)
			}
		} else if texto != c.EsperadoTexto {
			t.Errorf("cap %d %s: Go %q, Python %q", c.Capacidad, c.Nombre, texto, c.EsperadoTexto)
		}
	}
	for _, cap := range []int{61, 62, 63, 64, 65, 66, 67, 69, 70, 71, 72, 73, 74, 75, 76} {
		if conteo[cap] == 0 {
			t.Errorf("capacidad %d sin casos de paridad", cap)
		}
	}
	t.Logf("casos por capacidad: %v", conteo)
}

func calcular(nombre string) (float64, string, error) {
	switch nombre {
	// 61
	case "ha_m2":
		v, e := unidades.Convertir(2.5, "ha", "m2")
		return v, "", e
	case "carga_kg":
		v, e := unidades.Convertir(3, "carga_cafe", "kg")
		return v, "", e
	case "kgha_gm2":
		v, e := unidades.Convertir(150, "kg/ha", "g/m2")
		return v, "", e
	case "ppm_kgha":
		v, e := unidades.PpmSueloAKgHa(20, 20, 1.0)
		return v, "", e
	case "meq_ppm_k":
		return unidades.Meq100gAPpm(0.4, 39.10), "", nil
	case "fanegada_ha":
		v, e := unidades.Convertir(1, "fanegada", "ha")
		return v, "", e
	// 62
	case "vpn":
		v, e := finanzas.VPN(0.10, []float64{-1000, 500, 500, 500})
		return v, "", e
	case "tir":
		v, e := finanzas.TIR([]float64{-1000, 500, 500, 500})
		return v, "", e
	case "cuota":
		v, e := finanzas.CuotaFrancesa(1000000, 0.01, 12)
		return v, "", e
	case "ea":
		v, e := finanzas.TasaEfectivaAnual(0.12, 12)
		return v, "", e
	case "payback":
		v, e := finanzas.PaybackDescontado(0, []float64{-1000, 400, 400, 400})
		return v, "", e
	// 63
	case "festivos_2025":
		return float64(len(calendario.Festivos(2025))), "", nil
	case "festivos_2026":
		return float64(len(calendario.Festivos(2026))), "", nil
	case "pascua_2026":
		return 0, calendario.Pascua(2026).Format("2006-01-02"), nil
	case "chiquinquira_2026":
		for _, f := range calendario.Festivos(2026) {
			if f.Original.Month() == 7 && f.Original.Day() == 9 {
				return 0, f.Fecha.Format("2006-01-02"), nil
			}
		}
		return 0, "", nil
	case "reyes_2026":
		for _, f := range calendario.Festivos(2026) {
			if f.Nombre == "Día de los Reyes Magos" {
				return 0, f.Fecha.Format("2006-01-02"), nil
			}
		}
		return 0, "", nil
	// 64
	case "rrule_semanal_5a":
		r, e := recurrencias.ParseRRULE("FREQ=WEEKLY;BYDAY=MO,WE;COUNT=5")
		if e != nil {
			return 0, "", e
		}
		out, e := r.Expandir(time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC), 10)
		if e != nil {
			return 0, "", e
		}
		return 0, out[4].Format("2006-01-02"), nil
	case "rrule_mensual_ultimo_3o":
		r, e := recurrencias.ParseRRULE("FREQ=MONTHLY;BYMONTHDAY=-1;COUNT=3")
		if e != nil {
			return 0, "", e
		}
		out, e := r.Expandir(time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), 10)
		if e != nil {
			return 0, "", e
		}
		return 0, out[2].Format("2006-01-02"), nil
	case "cron_siguiente":
		c, e := recurrencias.ParseCron("30 6 * * 1-5")
		if e != nil {
			return 0, "", e
		}
		sig, e := c.Siguiente(time.Date(2026, 1, 2, 7, 0, 0, 0, time.UTC))
		return 0, sig.Format("2006-01-02 15:04"), e
	case "rrule_diaria_conteo":
		r, e := recurrencias.ParseRRULE("FREQ=DAILY;INTERVAL=2;COUNT=4")
		if e != nil {
			return 0, "", e
		}
		out, e := r.Expandir(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 10)
		return float64(len(out)), "", e
	// 65
	case "gdd":
		return gradosdia.GradosDiaDia(28, 16, 10, 30), "", nil
	case "gdd_techo":
		return gradosdia.GradosDiaDia(34, 16, 10, 30), "", nil
	case "horas_frio":
		return float64(gradosdia.HorasFrio([]float64{5, 6, 7.2, 8, 12, 20, 1}, 7.2)), "", nil
	case "utah":
		return gradosdia.UnidadesFrioUtah([]float64{5, 6, 7.2, 8, 12, 20, 1}), "", nil
	// 66
	case "et0_fao":
		r, e := et0.PenmanMonteith(et0.Entrada{LatitudGrados: 50.8, AltitudM: 100,
			DiaJuliano: 187, Tmax: 21.5, Tmin: 12.3, HRmax: 84, HRmin: 63,
			Viento2m: 2.78, RadiacionSolar: 22.07, HorasSol: -1})
		return r.ET0, "", e
	case "es25":
		return et0.PresionSaturacion(25), "", nil
	case "delta25":
		return et0.DeltaPendiente(25), "", nil
	case "ra_uccle":
		ra, _ := et0.RadiacionExtraterrestre(50.8, 187)
		return ra, "", nil
	case "hargreaves":
		v, e := et0.Hargreaves(4.4, 100, 28, 16)
		return v, "", e
	// 67
	case "taw", "raw", "ks_medio", "dr_dia2":
		s := balancehidrico.Suelo{CapacidadCampo: 0.32, PuntoMarchitez: 0.18,
			ProfundidadRaizM: 0.6, FraccionP: 0.5}
		switch nombre {
		case "taw":
			v, e := s.TAW()
			return v, "", e
		case "raw":
			v, e := s.RAW()
			return v, "", e
		case "ks_medio":
			v, e := s.Ks(63)
			return v, "", e
		default:
			out, e := balancehidrico.Simular(s, 40, []balancehidrico.DiaEntrada{
				{ET0: 4, Kc: 1, FraccionEfectiva: 0.8},
				{ET0: 4, Kc: 1, Lluvia: 50, FraccionEfectiva: 0.8},
			})
			if e != nil {
				return 0, "", e
			}
			return out[1].Dr, "", nil
		}
	// 69
	case "dap_kg", "urea_kg", "costo_total":
		urea := fertilizacion.Catalogo["urea"]
		urea.PrecioKg = 2000
		dap := fertilizacion.Catalogo["dap"]
		dap.PrecioKg = 3000
		kcl := fertilizacion.Catalogo["kcl"]
		kcl.PrecioKg = 2500
		m, e := fertilizacion.MezclaExacta(fertilizacion.Requerimiento{N: 120, P2O5: 46, K2O: 60},
			[3]fertilizacion.Fuente{urea, dap, kcl})
		if e != nil {
			return 0, "", e
		}
		switch nombre {
		case "dap_kg":
			return m.Lineas[1].KgHa, "", nil
		case "urea_kg":
			return m.Lineas[0].KgHa, "", nil
		default:
			return m.CostoTotalHa, "", nil
		}
	case "grado_n_mezcla":
		g, e := fertilizacion.GradoDeMezcla(
			[]fertilizacion.Fuente{fertilizacion.Catalogo["urea"], fertilizacion.Catalogo["kcl"]},
			[]float64{50, 50})
		return g.N, "", e
	// 70
	case "cal_al":
		v, e := enmiendas.CalPorAluminio(2, 1.65)
		return v, "", e
	case "cal_bases":
		v, e := enmiendas.CalPorSaturacionBases(10, 0.4, 0.7, 20, 1.0)
		return v, "", e
	case "yeso":
		v, e := enmiendas.YesoPorSodio(20, 20, 5, 30, 1.3, 90)
		return v, "", e
	case "eleccion_mg_alto":
		tipo, _, e := enmiendas.EleccionCal(4, 2)
		return 0, string(tipo), e
	case "eleccion_mg_bajo":
		tipo, _, e := enmiendas.EleccionCal(4, 0.3)
		return 0, string(tipo), e
	// 71
	case "caudal_boquilla":
		v, e := aspersion.CaudalBoquilla(200, 6, 0.5)
		return v, "", e
	case "producto_tanque":
		v, e := aspersion.ProductoPorTanque(2, 200, 400)
		return v, "", e
	case "dilucion":
		v, e := aspersion.Dilucion(480, 2.4, 200)
		return v, "", e
	case "cv":
		_, cv, e := aspersion.UniformidadBoquillas([]float64{0.8, 1.2})
		return cv, "", e
	// 72
	case "tiempo_aspersion":
		tasa, e := riego.TasaAplicacionAspersor(1200, 144)
		if e != nil {
			return 0, "", e
		}
		v, e := riego.TiempoRiegoAspersionHoras(25, tasa)
		return v, "", e
	case "tiempo_goteo":
		g := riego.Goteo{EmisoresPorPlanta: 2, CaudalEmisorLH: 2, PlantasHa: 5000}
		v, e := g.TiempoGoteoHoras(20, 0.9)
		return v, "", e
	case "cu":
		v, e := riego.UniformidadChristiansen([]float64{8, 12})
		return v, "", e
	case "hazen":
		v, e := riego.PerdidaHazenWilliams(100, 0.01, 0.075, 150)
		return v, "", e
	// 73
	case "plantas_marco":
		v, e := poblacion.PlantasHaMarco(2, 1)
		return v, "", e
	case "tresbolillo":
		v, e := poblacion.PlantasHaTresbolillo(3)
		return v, "", e
	case "humedad":
		v, e := poblacion.AjusteHumedad(1000, 20, 12)
		return v, "", e
	case "cargas":
		cargas, _ := poblacion.CargasCafe(1250)
		return cargas, "", nil
	// 74
	case "textura_franco":
		clase, e := suelo.TexturaUSDA(40, 40, 20)
		return 0, string(clase), e
	case "textura_arcilloso":
		clase, e := suelo.TexturaUSDA(30, 25, 45)
		return 0, string(clase), e
	case "cic":
		a := suelo.AnalisisFertilidad{Ca: 4, Mg: 1.5, K: 0.4, Na: 0.1, Al: 1, H: 0.5}
		return a.CIC(), "", nil
	case "sat_bases":
		a := suelo.AnalisisFertilidad{Ca: 4, Mg: 1.5, K: 0.4, Na: 0.1, Al: 1, H: 0.5}
		sat, e := a.Saturaciones()
		return sat.Bases, "", e
	case "ca_mg":
		a := suelo.AnalisisFertilidad{Ca: 4, Mg: 1.5, K: 0.4, Na: 0.1, Al: 1, H: 0.5}
		rel, e := a.Relaciones()
		return rel.CaMg, "", e
	// 75
	case "ras":
		v, e := calidadagua.RAS(6, 4, 2)
		return v, "", e
	case "tds":
		return calidadagua.TDSDesdeCE(1.2), "", nil
	case "ussl":
		ras, e := calidadagua.RAS(6, 4, 2)
		if e != nil {
			return 0, "", e
		}
		return 0, calidadagua.ClaseUSSL(1.2, ras), nil
	case "dureza":
		return calidadagua.DurezaMgLCaCO3(4, 2), "", nil
	// 76
	case "ventana_cafe_inicio":
		inicio, _, e := fenologia.VentanaCosecha("cafe", time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC))
		return 0, inicio.Format("2006-01-02"), e
	case "ventana_cacao_fin":
		_, fin, e := fenologia.VentanaCosecha("cacao", time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC))
		return 0, fin.Format("2006-01-02"), e
	case "etapas_cafe":
		etapas, e := fenologia.Etapas("cafe")
		return float64(len(etapas)), "", e
	case "duracion_etapa65":
		base := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
		d, _ := fenologia.DuracionEtapa([]fenologia.Registro{
			{Fecha: base, Codigo: 65, Lote: "lote1"},
			{Fecha: base.AddDate(0, 0, 20), Codigo: 69, Lote: "lote1"},
		}, 65)
		return float64(d), "", nil
	}
	return 0, "", &errorNombre{nombre}
}

type errorNombre struct{ nombre string }

func (e *errorNombre) Error() string { return "caso de paridad sin cálculo Go: " + e.nombre }
