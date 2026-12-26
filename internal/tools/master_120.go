package tools

// Catálogo maestro de 120 herramientas deterministas (familias 1-12).
// Origen: catálogo de Lucas Mateo Tabares Franco & Gemini recibido el
// 2026-12-15; el archivo llegó truncado en la herramienta 19, sin
// implementaciones ni tests, así que los motores se implementaron
// aquí en Go stdlib, 0 tokens, sin shell ni red. Despacho SOLO por
// nombre explícito ("nombre: datos") para no secuestrar conversación
// normal; las intenciones naturales siguen en las herramientas previas.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const MasterCatalogCount = 120

type MasterToolSpec struct {
	ID       int
	Family   string
	Name     string
	Summary  string
	Example  string
	ZeroCost bool
	Run      func(payload string, allowedRoot string) (string, error)
}

func MasterCatalog120() []MasterToolSpec {
	specs := make([]MasterToolSpec, 0, 120)
	add := func(id int, family, name, example string) {
		specs = append(specs, MasterToolSpec{ID: id, Family: family, Name: name,
			Summary: strings.ReplaceAll(name, "-", " ") + " (determinista, 0 tokens)",
			Example: example, ZeroCost: true,
			Run: func(payload string, allowedRoot string) (string, error) {
				return safeRunMaster(id, payload, allowedRoot)
			}})
	}
	_ = add
	add(1, "1. Contexto, Memoria y Ahorro de Tokens", "compresor-extractivo", "compresor-extractivo: max=80 | El café subió 12 por ciento en Sevilla. La roya bajó. Se decidió fertilizar 200 kilos por hectárea en enero.")
	add(2, "1. Contexto, Memoria y Ahorro de Tokens", "deduplicador-contexto", "deduplicador-contexto: uno\ndos\nuno\ntres\ndos")
	add(3, "1. Contexto, Memoria y Ahorro de Tokens", "chunker-estructurado", "chunker-estructurado: max=40 | # Título\nPrimera oración larga de prueba. Segunda oración también larga. Tercera oración final.")
	add(4, "1. Contexto, Memoria y Ahorro de Tokens", "presupuesto-prompt", "presupuesto-prompt: max=60 | sistema=Reglas cortas | pregunta=¿Cuánto cuesta? | evidencia=Precio 100 y precio 200 con detalle largo")
	add(5, "1. Contexto, Memoria y Ahorro de Tokens", "detector-redundancia-hilo", "detector-redundancia-hilo: precio del café hoy || precio del café hoy | clima en Sevilla")
	add(6, "1. Contexto, Memoria y Ahorro de Tokens", "extractor-hechos-clave", "extractor-hechos-clave: Se aprobó el presupuesto de 5000000 el 2026-12-15. Texto sin datos. No se enviará sin firma.")
	add(7, "1. Contexto, Memoria y Ahorro de Tokens", "mapeador-referencias", "mapeador-referencias: punto 2 || alfa | beta | gamma")
	add(8, "1. Contexto, Memoria y Ahorro de Tokens", "puntuador-relevancia-bm25", "puntuador-relevancia-bm25: fertilización café || la fertilización del café con humato | el clima y la lluvia | café café café")
	add(9, "1. Contexto, Memoria y Ahorro de Tokens", "empaquetador-evidencia", "empaquetador-evidencia: Fuente uno verificada | Fuente dos verificada")
	add(10, "1. Contexto, Memoria y Ahorro de Tokens", "auditor-gasto-sesion", "auditor-gasto-sesion: locales=18, llm=2, tokens=750")
	add(11, "2. Razonamiento Lógico, Reglas y Decisión", "evaluador-reglas", "evaluador-reglas: edad>=18 && saldo>100 | edad=25, saldo=300")
	add(12, "2. Razonamiento Lógico, Reglas y Decisión", "matriz-decision-ponderada", "matriz-decision-ponderada: pesos=0.6,0.4 | A:9,6 | B:7,10")
	add(13, "2. Razonamiento Lógico, Reglas y Decisión", "arbol-clasificacion-reglas", "arbol-clasificacion-reglas: score>=80->Alto; score>=50->Medio; default->Bajo | score=65")
	add(14, "2. Razonamiento Lógico, Reglas y Decisión", "verificador-consistencia-datos", "verificador-consistencia-datos: subtotal=100, impuesto=19, total=119")
	add(15, "2. Razonamiento Lógico, Reglas y Decisión", "calculadora-probabilidad-riesgo", "calculadora-probabilidad-riesgo: p=0.2, impacto=50000, n=5")
	add(16, "2. Razonamiento Lógico, Reglas y Decisión", "simulador-escenarios-parametrico", "simulador-escenarios-parametrico: base=1000, pesimista=-15%, optimista=25%")
	add(17, "2. Razonamiento Lógico, Reglas y Decisión", "resolutor-restricciones-lineales", "resolutor-restricciones-lineales: total=1000 | A:300..500 | B:400..700")
	add(18, "2. Razonamiento Lógico, Reglas y Decisión", "detector-anomalias-reglas", "detector-anomalias-reglas: 10, 11, 10, 95, 11")
	add(19, "2. Razonamiento Lógico, Reglas y Decisión", "generador-checklist-reglas", "generador-checklist-reglas: revisar datos; firmar; enviar")
	add(20, "2. Razonamiento Lógico, Reglas y Decisión", "calculadora-bayes-discreta", "calculadora-bayes-discreta: prior=0.1, sensibilidad=0.9, especificidad=0.95")
	add(21, "3. Búsqueda Local, Indexación y Recuperación", "buscador-exacto-literal", "buscador-exacto-literal: café || línea sin nada\nel café de Sevilla\notra línea")
	add(22, "3. Búsqueda Local, Indexación y Recuperación", "buscador-fuzzy-edicion", "buscador-fuzzy-edicion: cafe || café | casa | cafeto | perro")
	add(23, "3. Búsqueda Local, Indexación y Recuperación", "indice-invertido-local", "indice-invertido-local: el café crece | la roya ataca el café")
	add(24, "3. Búsqueda Local, Indexación y Recuperación", "extractor-secciones-markdown", "extractor-secciones-markdown: # Intro\nTexto\n## Método\nMás texto")
	add(25, "3. Búsqueda Local, Indexación y Recuperación", "extractor-bloques-codigo", "extractor-bloques-codigo: ```go\nfunc main(){}\n```\ntexto\n```python\nprint(1)\n```")
	add(26, "3. Búsqueda Local, Indexación y Recuperación", "buscador-logs-estructurado", "buscador-logs-estructurado: nivel=ERROR | 2026-12-15 INFO ok\n2026-12-15 ERROR fallo\n2026-12-15 WARN aviso")
	add(27, "3. Búsqueda Local, Indexación y Recuperación", "correlacionador-eventos", "correlacionador-eventos: 09:01 login\n09:01 pago\n09:02 login\n10:00 pago")
	add(28, "3. Búsqueda Local, Indexación y Recuperación", "comparador-indices-documentales", "comparador-indices-documentales: café, roya, suelo || café, clima, suelo")
	add(29, "3. Búsqueda Local, Indexación y Recuperación", "buscador-similitud-coseno-local", "buscador-similitud-coseno-local: fertilización café || fertilización del café | lluvia y clima")
	add(30, "3. Búsqueda Local, Indexación y Recuperación", "extractor-tablas-markdown", "extractor-tablas-markdown: | Nombre | Valor |\n|---|---|\n| café | 10 |\n| roya | 3 |")
	add(31, "4. Código, Configuración, Repositorios y DevOps", "analizador-go-ast-ligero", "analizador-go-ast-ligero: package main\nimport \"fmt\"\ntype T struct{}\nfunc main(){ fmt.Println(1) }")
	add(32, "4. Código, Configuración, Repositorios y DevOps", "detector-secretos-locales", "detector-secretos-locales: clave = \"sk-1234567890abcdef1234567890\" \nnormal = 1")
	add(33, "4. Código, Configuración, Repositorios y DevOps", "analizador-env-config", "analizador-env-config: API_KEY=secreto\nVACIA=\nAPI_KEY=otro\nMODO=prod")
	add(34, "4. Código, Configuración, Repositorios y DevOps", "lector-git-estado-local", "lector-git-estado-local:  M archivo.go\n?? nuevo.txt\nA  listo.go")
	add(35, "4. Código, Configuración, Repositorios y DevOps", "contador-complejidad-archivo", "contador-complejidad-archivo: func a(){\n if x { return }\n for i:=0;i<3;i++ {}\n}")
	add(36, "4. Código, Configuración, Repositorios y DevOps", "verificador-enlaces-locales", "verificador-enlaces-locales: [local](docs/guia.md) y [web](https://example.com) y [mal](../fuera.md)")
	add(37, "4. Código, Configuración, Repositorios y DevOps", "formateador-tablas-markdown", "formateador-tablas-markdown: | Nombre | Valor |\n| café | 10 |\n| roya | 300 |")
	add(38, "4. Código, Configuración, Repositorios y DevOps", "extractor-endpoints-rutas", "extractor-endpoints-rutas: GET /api/cafe\nrouter.POST(\"/api/pago\", handler)\napp.get('/salud')")
	add(39, "4. Código, Configuración, Repositorios y DevOps", "comparador-esquemas-json", "comparador-esquemas-json: {\"a\":1,\"b\":\"x\"} || {\"a\":2,\"c\":true}")
	add(40, "4. Código, Configuración, Repositorios y DevOps", "generador-changelog-convencional", "generador-changelog-convencional: feat: nueva herramienta\nfix: corrige cálculo\ndocs: actualiza guía")
	add(41, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "suavizador-series", "suavizador-series: ventana=3 | 10, 12, 14, 16, 18")
	add(42, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "detector-cambios-tendencia", "detector-cambios-tendencia: 10, 12, 14, 20, 26, 32")
	add(43, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "calculadora-correlacion-regresion", "calculadora-correlacion-regresion: x=1200,1400,1600 | y=18,22,27 | predecir=1700")
	add(44, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "normalizador-escalas", "normalizador-escalas: 10, 20, 30, 40")
	add(45, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "pivotador-rapido-csv", "pivotador-rapido-csv: finca,valor\nA,10\nB,5\nA,7")
	add(46, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "detector-duplicados-aproximados", "detector-duplicados-aproximados: Informe café 2026\ninforme cafe 2026\notro tema")
	add(47, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "generador-histograma-ascii", "generador-histograma-ascii: bins=4 | 1,2,2,3,4,5,6,9")
	add(48, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "calculadora-intervalos-confianza", "calculadora-intervalos-confianza: 10, 12, 14, 16, 18")
	add(49, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "conversor-coordenadas-geo", "conversor-coordenadas-geo: 4.2699, -75.9")
	add(50, "5. Datos, Gráficos, Series y Análisis Cuantitativo", "calculadora-interpolacion-lineal", "calculadora-interpolacion-lineal: x0=0, y0=10, x1=10, y1=30, x=4")
	add(51, "6. Documentos, Redacción Técnica y Citación", "contador-terminos-frecuentes", "contador-terminos-frecuentes: café café roya café suelo roya")
	add(52, "6. Documentos, Redacción Técnica y Citación", "detector-frases-largas-pasivas", "detector-frases-largas-pasivas: Esta es una frase muy larga que sigue y sigue con muchas palabras para superar el límite recomendado de lectura clara en documentos técnicos de la finca. El informe fue revisado.")
	add(53, "6. Documentos, Redacción Técnica y Citación", "generador-indice-automatico", "generador-indice-automatico: # Introducción\nTexto\n## Método\n## Resultados")
	add(54, "6. Documentos, Redacción Técnica y Citación", "verificador-citas-referencias", "verificador-citas-referencias: Según Pérez (2020) y [2] el café responde.\nReferencias:\nPérez (2020) Café.\n[1] Otro estudio.")
	add(55, "6. Documentos, Redacción Técnica y Citación", "formateador-bibliografia", "formateador-bibliografia: Tabares Franco|2026|Ácidos húmicos en Colombia|Zenodo")
	add(56, "6. Documentos, Redacción Técnica y Citación", "limpiador-markdown-pegado", "limpiador-markdown-pegado: <p>Hola</p> [enlace](https://example.com/?utm_source=x&id=1)\n\n\n\nTexto")
	add(57, "6. Documentos, Redacción Técnica y Citación", "comparador-borradores-metricas", "comparador-borradores-metricas: El café crece bien en Sevilla con buen suelo. || El café crece en Sevilla. La roya preocupa.")
	add(58, "6. Documentos, Redacción Técnica y Citación", "extractor-glosario-terminos", "extractor-glosario-terminos: humato: sustancia orgánica\nroya: enfermedad foliar\ncafé: cultivo")
	add(59, "6. Documentos, Redacción Técnica y Citación", "generador-resumen-ejecutivo-estructurado", "generador-resumen-ejecutivo-estructurado: Se decidió fertilizar en enero con 200 kilos. El presupuesto es 5000000. La roya bajó 12 por ciento.")
	add(60, "6. Documentos, Redacción Técnica y Citación", "contador-silabas-fonetica", "contador-silabas-fonetica: café fertilización Sevilla")
	add(61, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "planificador-bloques-tiempo", "planificador-bloques-tiempo: inicio=08:00 | revisar:60 | llamada:30 | informe:90")
	add(62, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "detector-conflictos-agenda", "detector-conflictos-agenda: reunión 09:00-10:00 | visita 09:30-11:00 | almuerzo 12:00-13:00")
	add(63, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "calculadora-cuenta-regresiva", "calculadora-cuenta-regresiva: desde=2026-12-15, hasta=2026-12-25")
	add(64, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "programador-recurrencias", "programador-recurrencias: inicio=2026-12-15, cada=7, veces=4")
	add(65, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "rastreador-rachas-habitos", "rastreador-rachas-habitos: 1,1,0,1,1,1,0,1")
	add(66, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "calculadora-horas-efectivas", "calculadora-horas-efectivas: inicio=08:00, fin=17:00, pausa=60")
	add(67, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "convertidor-cron-legible", "convertidor-cron-legible: 0 7 * * 1-5")
	add(68, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "calculadora-ventanas-sla", "calculadora-ventanas-sla: inicio=2026-12-15 08:00, horas=24, ahora=2026-12-15 20:00")
	add(69, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "calculadora-edad-exacta", "calculadora-edad-exacta: nacimiento=1990-05-10, hasta=2026-12-15")
	add(70, "7. Tiempo, Agenda, Tareas y Ventanas Operativas", "conversor-unidades-tiempo", "conversor-unidades-tiempo: valor=2, desde=horas, hasta=minutos")
	add(71, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-cuota-prestamo", "calculadora-cuota-prestamo: monto=18000000, tasa=1.4%, meses=36")
	add(72, "8. Finanzas Personales, Presupuestos e Impuestos", "simulador-ahorro-meta", "simulador-ahorro-meta: meta=10000000, inicial=1000000, aporte=500000, tasa=0.5%")
	add(73, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-impuestos-iva-retencion", "calculadora-impuestos-iva-retencion: base=100000, iva=19%, retencion=2.5%")
	add(74, "8. Finanzas Personales, Presupuestos e Impuestos", "divisor-cuentas-gastos", "divisor-cuentas-gastos: total=90000, personas=3")
	add(75, "8. Finanzas Personales, Presupuestos e Impuestos", "conversor-moneda-tasa-fija", "conversor-moneda-tasa-fija: monto=100, tasa=4000")
	add(76, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-depreciacion-activos", "calculadora-depreciacion-activos: costo=10000000, residual=1000000, vida=5, anos=2")
	add(77, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-punto-equilibrio-negocio", "calculadora-punto-equilibrio-negocio: fijos=5000000, precio=20000, variable=12000")
	add(78, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-inflacion-poder-adquisitivo", "calculadora-inflacion-poder-adquisitivo: monto=1000000, anos=5, inflacion=6%")
	add(79, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-descuentos-encadenados", "calculadora-descuentos-encadenados: precio=100000, descuentos=10%,20%")
	add(80, "8. Finanzas Personales, Presupuestos e Impuestos", "calculadora-rentabilidad-inversion", "calculadora-rentabilidad-inversion: inicial=1000000, final=1500000, anos=3")
	add(81, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-ritmo-entrenamiento", "calculadora-ritmo-entrenamiento: distancia=10, tiempo=50")
	add(82, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-volumen-carga-entrenamiento", "calculadora-volumen-carga-entrenamiento: series=4, repeticiones=10, peso=60")
	add(83, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-hidratacion-base", "calculadora-hidratacion-base: peso=70, actividad=60")
	add(84, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-macros-porcion", "calculadora-macros-porcion: calorias=2000, proteina=30%, carbohidratos=40%, grasa=30%")
	add(85, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-zonas-frecuencia-base", "calculadora-zonas-frecuencia-base: edad=40")
	add(86, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-sueno-ciclos", "calculadora-sueno-ciclos: despertar=06:00")
	add(87, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-indice-masa-referencia", "calculadora-indice-masa-referencia: peso=70, altura=1.75")
	add(88, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-gasto-energetico-formula", "calculadora-gasto-energetico-formula: peso=70, altura=175, edad=40, sexo=hombre, actividad=1.55")
	add(89, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-porcentaje-grasa-referencia", "calculadora-porcentaje-grasa-referencia: cintura=85, cuello=38, altura=175, sexo=hombre")
	add(90, "9. Salud, Bienestar y Actividad Física (No Médico)", "calculadora-calorias-actividad-met", "calculadora-calorias-actividad-met: met=8, peso=70, minutos=30")
	add(91, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-tiempo-viaje-eta", "calculadora-tiempo-viaje-eta: distancia=120, velocidad=60, salida=08:00")
	add(92, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-consumo-combustible", "calculadora-consumo-combustible: distancia=300, consumo=8, precio=16000")
	add(93, "10. Viajes, Logística, Rutas y Movilidad", "planificador-itinerario-dias", "planificador-itinerario-dias: dias=3 | museo | finca | río | mercado")
	add(94, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-peso-equipaje", "calculadora-peso-equipaje: limite=23 | ropa:10 | libros:5 | equipo:9")
	add(95, "10. Viajes, Logística, Rutas y Movilidad", "conversor-tallas-medidas-viaje", "conversor-tallas-medidas-viaje: valor=180, desde=cm, hasta=pulgadas")
	add(96, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-presupuesto-viaje", "calculadora-presupuesto-viaje: dias=3, personas=2, transporte=300000, hospedaje=200000, comida=100000, actividades=50000")
	add(97, "10. Viajes, Logística, Rutas y Movilidad", "generador-lista-equipaje", "generador-lista-equipaje: destino=Sevilla, dias=3, clima=lluvia")
	add(98, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-capacidad-carga-vehiculo", "calculadora-capacidad-carga-vehiculo: capacidad=1000, pasajeros=4, peso_pasajero=75, carga=400")
	add(99, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-rendimiento-flota", "calculadora-rendimiento-flota: A:300,24 | B:200,20")
	add(100, "10. Viajes, Logística, Rutas y Movilidad", "calculadora-tarifa-trayecto", "calculadora-tarifa-trayecto: base=5000, km=12, tarifa_km=1500, minutos=20, tarifa_minuto=300")
	add(101, "11. Aprendizaje, Estudio y Memoria Activa", "generador-tarjetas-repaso-leitner", "generador-tarjetas-repaso-leitner: humato=sustancia orgánica | roya=enfermedad foliar")
	add(102, "11. Aprendizaje, Estudio y Memoria Activa", "calculadora-retencion-repaso", "calculadora-retencion-repaso: dias=7, estabilidad=10")
	add(103, "11. Aprendizaje, Estudio y Memoria Activa", "analizador-vocabulario-texto", "analizador-vocabulario-texto: café café roya suelo café clima")
	add(104, "11. Aprendizaje, Estudio y Memoria Activa", "generador-esquema-estudio", "generador-esquema-estudio: tema=fertilización | humato | dosis | medición")
	add(105, "11. Aprendizaje, Estudio y Memoria Activa", "calculadora-progreso-objetivos", "calculadora-progreso-objetivos: actual=75, meta=100")
	add(106, "11. Aprendizaje, Estudio y Memoria Activa", "extractor-preguntas-definiciones", "extractor-preguntas-definiciones: El humato es una sustancia orgánica. La roya es una enfermedad foliar.")
	add(107, "11. Aprendizaje, Estudio y Memoria Activa", "comparador-listas-dominio", "comparador-listas-dominio: sé: café, roya, suelo || quiero: café, dosis, medición")
	add(108, "11. Aprendizaje, Estudio y Memoria Activa", "calculadora-ponderacion-calificaciones", "calculadora-ponderacion-calificaciones: notas=4,5,3 | pesos=30%,40%,30%")
	add(109, "11. Aprendizaje, Estudio y Memoria Activa", "organizador-fuentes-estudio", "organizador-fuentes-estudio: https://zenodo.org/records/1\nhttps://example.com/articulo\nhttps://zenodo.org/records/1")
	add(110, "11. Aprendizaje, Estudio y Memoria Activa", "generador-flashcards-tsv", "generador-flashcards-tsv: humato=sustancia orgánica | roya=enfermedad foliar")
	add(111, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "verificador-permisos-ruta", "verificador-permisos-ruta: README.md")
	add(112, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "auditor-integridad-hashes", "auditor-integridad-hashes: texto=hola | esperado=2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824")
	add(113, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "sanitizador-entradas-texto", "sanitizador-entradas-texto: <script>alert(1)</script> Hola   mundo")
	add(114, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "verificador-rate-limit-local", "verificador-rate-limit-local: limite=3, ventana=60, eventos=0,10,20,30")
	add(115, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "registrador-auditoria-jsonl", "registrador-auditoria-jsonl: evento=prueba, fecha=2026-12-15T08:00:00Z, prev=abc")
	add(116, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "verificador-circuit-breaker", "verificador-circuit-breaker: fallos=6, umbral=5, exitos=0")
	add(117, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "validador-estructura-respuesta", "validador-estructura-respuesta: requeridos=nombre,total | {\"nombre\":\"café\",\"total\":10}")
	add(118, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "generador-respaldo-manifiesto", "generador-respaldo-manifiesto: a.txt|100|abc123\nb.txt|200|def456")
	add(119, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "diagnostico-entorno-go", "diagnostico-entorno-go: entorno")
	add(120, "12. Seguridad Local, Permisos, Auditoría y Resiliencia", "auditor-politica-seguridad", "auditor-politica-seguridad: shell=false, cookies=false, secretos=false, https=true, permisos=allowlist")
	return specs
}

// extractMasterPayload preserves leading status-column spaces for tool #34
// (lector-git-estado-local), where " M file.go" means unstaged modified.
func extractMasterPayload(id int, prefix, raw string) string {
	if id != 34 {
		return strings.TrimSpace(raw)
	}
	raw = strings.TrimLeft(raw, "\r\n")
	raw = strings.TrimRight(raw, " \t\r\n")
	if strings.HasSuffix(prefix, ":") && strings.HasPrefix(raw, " ") {
		// Drop the single separator space after ":" unless the raw string
		// already looks like an unstaged porcelain entry (" M file.go") with
		// no extra separator space.
		if !(len(raw) >= 4 && raw[1] != ' ' && raw[2] == ' ' && raw[3] != ' ') {
			raw = raw[1:]
		}
	}
	return raw
}

// TryMaster120 despacha solo por nombre explícito o catalogo-120.
func TryMaster120(input, allowedRoot string) (string, bool) {
	if utf8.RuneCountInString(input) > maxInputRunes {
		return "", false
	}
	trimmed := strings.TrimSpace(input)
	low := fold(trimmed)
	if low == "catalogo-120" || low == "catalogo maestro 120" || low == "herramientas 120" {
		var b strings.Builder
		b.WriteString("🧰 Catálogo maestro: 120 herramientas deterministas en Go (0 tokens). Uso: «nombre: datos».\n")
		last := ""
		for _, s := range MasterCatalog120() {
			if s.Family != last {
				fmt.Fprintf(&b, "\n%s:\n", s.Family)
				last = s.Family
			}
			fmt.Fprintf(&b, "• %s\n", s.Name)
		}
		return strings.TrimSpace(b.String()), true
	}
	for _, s := range MasterCatalog120() {
		for _, prefix := range []string{s.Name + ":", s.Name + " "} {
			if strings.HasPrefix(low, prefix) {
				payload := extractMasterPayload(s.ID, prefix, trimmed[len(prefix):])
				if strings.TrimSpace(payload) == "" {
					return "Faltan datos. Ejemplo: «" + s.Example + "»", true
				}
				out, err := s.Run(payload, allowedRoot)
				if err != nil {
					return "No pude ejecutar " + s.Name + ": " + err.Error(), true
				}
				return out, true
			}
		}
	}
	return "", false
}

// TryMasterCatalog120 es el contrato de la ampliación: salida con
// «Resultado», errores «Error en `nombre`» y listado numerado.
func TryMasterCatalog120(input, allowedRoot string) (string, bool) {
	if utf8.RuneCountInString(input) > maxInputRunes {
		return "", false
	}
	trimmed := strings.TrimSpace(input)
	low := fold(trimmed)
	if low == "catalogo 120" || low == "catalogo-120" || low == "catalogo maestro 120" || low == "herramientas 120" {
		var b strings.Builder
		b.WriteString("🧰 Catálogo maestro: 120 herramientas deterministas en Go (0 tokens). Uso: «nombre: datos».\n")
		last := ""
		for _, s := range MasterCatalog120() {
			if s.Family != last {
				fmt.Fprintf(&b, "\n%s:\n", s.Family)
				last = s.Family
			}
			fmt.Fprintf(&b, "[%d] `%s` — %s\n", s.ID, s.Name, s.Summary)
		}
		return strings.TrimSpace(b.String()), true
	}
	for _, s := range MasterCatalog120() {
		for _, prefix := range []string{s.Name + ":", s.Name + " "} {
			if strings.HasPrefix(low, prefix) {
				payload := extractMasterPayload(s.ID, prefix, trimmed[len(prefix):])
				if strings.TrimSpace(payload) == "" {
					return fmt.Sprintf("Error en `%s`: faltan datos. Ejemplo: «%s»", s.Name, s.Example), true
				}
				out, err := s.Run(payload, allowedRoot)
				if err != nil {
					return fmt.Sprintf("Error en `%s`: %s", s.Name, err.Error()), true
				}
				// Seguridad: traversal y denegaciones se reportan como error.
				if strings.Contains(out, "rechazada por salir") || strings.Contains(out, "sin raíz autorizada") {
					return fmt.Sprintf("Error en `%s`: %s", s.Name, out), true
				}
				return fmt.Sprintf("Resultado `%s`: %s", s.Name, out), true
			}
		}
	}
	return "", false
}

// ---- helpers deterministas compartidos ----
var mNumRe = regexp.MustCompile(`-?\d[\d.,]*`)
var mKVRe = regexp.MustCompile(`([A-Za-z_áéíóúñ][A-Za-z0-9_áéíóúñ]*)\s*=\s*([^,|;\n]+)`)
var mThousandsCommaRe = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+,\d+$`)
var mClockRe = regexp.MustCompile(`(\d{1,2}):(\d{2})`)
var mISODateRe = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
var mDigitRe = regexp.MustCompile(`\d`)
var mRuleAtomRe = regexp.MustCompile(`([A-Za-z_]+)\s*(>=|<=|==|!=|>|<)\s*(-?[\d.,]+)`)
var mTreeCondRe = regexp.MustCompile(`([A-Za-z_]+)\s*(>=|<=|>|<|==)\s*(-?[\d.,]+)`)
var mConstraintRangeRe = regexp.MustCompile(`([^:|]+):\s*(-?[\d.,]+)\.\.(-?[\d.,]+)`)
var mCodeFenceRe = regexp.MustCompile("(?s)```([A-Za-z0-9_+-]*)\\n(.*?)```")
var mSecretSkRe = regexp.MustCompile(`sk-[A-Za-z0-9_-]{16,}`)
var mSecretGhRe = regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`)
var mSecretAwsRe = regexp.MustCompile(`AKIA[0-9A-Z]{16}`)
var mSecretAssignRe = regexp.MustCompile(`(?i)(api[_-]?key|secret|password|token)\s*[:=]\s*["'][^"']{8,}["']`)
var mSecretPemRe = regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)
var mMdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
var mEndpointRe = regexp.MustCompile(`(?i)\b(GET|POST|PUT|PATCH|DELETE)\b[^/\n]*?(/[A-Za-z0-9_./:{}-]*)`)
var mConvCommitRe = regexp.MustCompile(`^(\w+)(\([^)]*\))?!?:\s*(.+)$`)
var mPassiveVoiceRe = regexp.MustCompile(`(?i)\b(es|son|fue|fueron|será|serán)\s+\w+(ado|ada|ados|adas|ido|ida|idos|idas)\b`)
var mBracketRefRe = regexp.MustCompile(`\[(\d+)\]`)
var mAuthorYearRe = regexp.MustCompile(`\b[A-ZÁÉÍÓÚ][a-záéíóú]+ \(\d{4}\)`)
var mHTMLTagRe = regexp.MustCompile(`<[^>]+>`)
var mUTMRe = regexp.MustCompile(`([?&])utm_[^&\s)]+&?`)
var mMultiNLRe = regexp.MustCompile(`\n{3,}`)
var mTimeRangeRe = regexp.MustCompile(`(\d{1,2}:\d{2})\s*-\s*(\d{1,2}:\d{2})`)
var mIsAreRe = regexp.MustCompile(`(?i)^(.+?)\s+(es|son)\s+(.+)$`)
var mHexHashRe = regexp.MustCompile(`^[0-9a-fA-F]{32,128}$`)
var mScriptTagRe = regexp.MustCompile(`(?is)<script.*?</script>`)
var mMultiSpaceRe = regexp.MustCompile(`[ \t]{2,}`)
var mDescuentosRe = regexp.MustCompile(`(?i)descuentos`)
var mEventsRe = regexp.MustCompile(`(?i)\beventos\s*=\s*([\d.,\s-]+)`)

func mParseNum(s string) (float64, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if s == "" {
		return 0, false
	}
	if strings.Contains(s, ".") && strings.Contains(s, ",") {
		if strings.LastIndex(s, ",") > strings.LastIndex(s, ".") {
			s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	} else if strings.Contains(s, ",") {
		parts := strings.Split(s, ",")
		if len(parts) == 2 && len(parts[1]) != 3 {
			s = parts[0] + "." + parts[1]
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}
func mNums(s string) []float64 {
	// Remove key=value labels' digits? No: values are the numbers wanted;
	// dates/times are handled by their own tools before calling this.
	var out []float64
	for _, tok := range mNumRe.FindAllString(s, -1) {
		tok = strings.TrimRight(tok, ".,")
		if strings.Contains(tok, ",") && !mThousandsCommaRe.MatchString(tok) {
			for _, part := range strings.Split(tok, ",") {
				if v, ok := mParseNum(part); ok {
					out = append(out, v)
				}
			}
			continue
		}
		if v, ok := mParseNum(tok); ok {
			out = append(out, v)
		}
	}
	return out
}
func mKV(s string) map[string]string {
	out := map[string]string{}
	for _, m := range mKVRe.FindAllStringSubmatch(s, -1) {
		out[fold(strings.TrimSpace(m[1]))] = strings.TrimSpace(m[2])
	}
	return out
}
func mKVNum(kv map[string]string, keys ...string) (float64, bool) {
	for _, k := range keys {
		if raw, ok := kv[k]; ok {
			if v, ok2 := mParseNum(raw); ok2 {
				return v, true
			}
			if ns := mNums(raw); len(ns) > 0 {
				return ns[0], true
			}
		}
	}
	return 0, false
}
func mNeed(kv map[string]string, keys ...string) (float64, error) {
	if v, ok := mKVNum(kv, keys...); ok {
		return v, nil
	}
	return 0, fmt.Errorf("falta %s (ejemplo: %s=valor)", keys[0], keys[0])
}
func mParts(s string) []string {
	s = strings.ReplaceAll(s, "||", "|")
	f := strings.FieldsFunc(s, func(r rune) bool { return r == '|' || r == '\n' || r == ';' })
	var out []string
	for _, p := range f {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
func mLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}
func mWords(s string) []string {
	return strings.FieldsFunc(fold(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}
func mSentences(s string) []string {
	f := strings.FieldsFunc(s, func(r rune) bool { return r == '.' || r == '!' || r == '?' || r == '\n' })
	var out []string
	for _, p := range f {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
func mF(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	s := strconv.FormatFloat(v, 'f', 4, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		s = "0"
	}
	return s
}
func mMean(ns []float64) float64 {
	t := 0.0
	for _, n := range ns {
		t += n
	}
	if len(ns) == 0 {
		return 0
	}
	return t / float64(len(ns))
}
func mSD(ns []float64) float64 {
	m := mMean(ns)
	t := 0.0
	for _, n := range ns {
		t += (n - m) * (n - m)
	}
	if len(ns) == 0 {
		return 0
	}
	return math.Sqrt(t / float64(len(ns)))
}
func mSorted(ns []float64) []float64 {
	out := append([]float64(nil), ns...)
	sort.Float64s(out)
	return out
}
func mMedian(ns []float64) float64 {
	s := mSorted(ns)
	if len(s) == 0 {
		return 0
	}
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}
func mJaccard(a, b string) float64 {
	sa, sb := map[string]bool{}, map[string]bool{}
	for _, w := range mWords(a) {
		sa[w] = true
	}
	for _, w := range mWords(b) {
		sb[w] = true
	}
	inter, union := 0, 0
	for w := range sa {
		union++
		if sb[w] {
			inter++
		}
	}
	for w := range sb {
		if !sa[w] {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}
func mEdit(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
func mClock(s string) (int, bool) {
	m := mClockRe.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	return h*60 + mi, true
}
func mClockStr(min int) string {
	min = ((min % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}
func mDate(s string) (time.Time, bool) {
	m := mISODateRe.FindString(s)
	if m == "" {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", m)
	return t, err == nil
}

var mStop = map[string]bool{"el": true, "la": true, "los": true, "las": true, "de": true, "del": true, "en": true, "y": true, "o": true, "a": true, "un": true, "una": true, "con": true, "por": true, "para": true, "que": true, "es": true, "se": true, "su": true, "al": true, "lo": true, "como": true, "mas": true, "the": true, "and": true, "of": true, "to": true, "in": true}

func mTopWords(s string, n int) [][2]interface{} {
	counts := map[string]int{}
	for _, w := range mWords(s) {
		if !mStop[w] && utf8.RuneCountInString(w) > 2 {
			counts[w]++
		}
	}
	type kv struct {
		w string
		c int
	}
	var arr []kv
	for w, c := range counts {
		arr = append(arr, kv{w, c})
	}
	sort.Slice(arr, func(i, j int) bool {
		if arr[i].c != arr[j].c {
			return arr[i].c > arr[j].c
		}
		return arr[i].w < arr[j].w
	})
	var out [][2]interface{}
	for i := 0; i < len(arr) && i < n; i++ {
		out = append(out, [2]interface{}{arr[i].w, arr[i].c})
	}
	return out
}
func mJoinNums(ns []float64) string {
	var p []string
	for _, n := range ns {
		p = append(p, mF(n))
	}
	return strings.Join(p, ", ")
}

// safeRunMaster wraps runMaster with panic recovery so an unexpected
// edge-case input in any of the 120 master tools returns an error
// instead of crashing the Chase process.
func safeRunMaster(id int, p string, root string) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			out = ""
			err = fmt.Errorf("pánico recuperado en herramienta maestra #%d: %v", id, r)
		}
	}()
	return runMaster(id, p, root)
}

func runMaster(id int, p string, root string) (string, error) {
	kv := mKV(p)
	switch id {
	// Familia 1
	case 1:
		max := 280.0
		if v, ok := mKVNum(kv, "max"); ok {
			max = v
		}
		text := p
		if i := strings.Index(p, "|"); i >= 0 {
			text = p[i+1:]
		}
		sents := mSentences(text)
		type sc struct {
			i     int
			s     string
			score float64
		}
		var arr []sc
		for i, s := range sents {
			score := float64(len(mWords(s)))
			if mDigitRe.MatchString(s) {
				score += 20
			}
			arr = append(arr, sc{i, s, score})
		}
		sort.Slice(arr, func(a, b int) bool { return arr[a].score > arr[b].score })
		chosen := map[int]string{}
		total := 0
		for _, a := range arr {
			if total+len([]rune(a.s)) <= int(max) || total == 0 {
				chosen[a.i] = a.s
				total += len([]rune(a.s)) + 2
			}
		}
		var out []string
		for i := range sents {
			if s, ok := chosen[i]; ok {
				out = append(out, s)
			}
		}
		return fmt.Sprintf("Comprimido extractivo (%d→%d caracteres, 0 tokens): %s", len([]rune(text)), total, strings.Join(out, ". ")), nil
	case 2:
		seen := map[string]bool{}
		var out []string
		dup := 0
		for _, l := range mLines(p) {
			k := fold(l)
			if seen[k] {
				dup++
				continue
			}
			seen[k] = true
			out = append(out, l)
		}
		return fmt.Sprintf("Sin duplicados (%d repetidas eliminadas):\n%s", dup, strings.Join(out, "\n")), nil
	case 3:
		max := 500.0
		if v, ok := mKVNum(kv, "max"); ok {
			max = v
		}
		text := p
		if i := strings.Index(p, "|"); i >= 0 {
			text = strings.TrimSpace(p[i+1:])
		}
		var chunks []string
		cur := ""
		for _, unit := range mSentences(text) {
			if len([]rune(cur))+len([]rune(unit)) > int(max) && cur != "" {
				chunks = append(chunks, cur)
				cur = ""
			}
			if cur != "" {
				cur += ". "
			}
			cur += unit
		}
		if cur != "" {
			chunks = append(chunks, cur)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d bloques (máx %s caracteres):", len(chunks), mF(max))
		for i, c := range chunks {
			fmt.Fprintf(&b, "\n[%d] %s", i+1, c)
		}
		return b.String(), nil
	case 4:
		max, err := mNeed(kv, "max")
		if err != nil {
			return "", err
		}
		parts := mParts(p)
		var out []string
		used := 0
		for _, part := range parts {
			if strings.HasPrefix(fold(part), "max=") {
				continue
			}
			r := []rune(part)
			if used+len(r) > int(max) {
				if used < int(max) {
					out = append(out, string(r[:int(max)-used])+"…")
				}
				break
			}
			out = append(out, part)
			used += len(r)
		}
		return fmt.Sprintf("Presupuesto de prompt: %d/%s caracteres usados.\n%s", used, mF(max), strings.Join(out, "\n")), nil
	case 5:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: consulta nueva || previa1 | previa2")
		}
		best := 0.0
		bestTxt := ""
		for _, prev := range mParts(sides[1]) {
			j := mJaccard(sides[0], prev)
			if j > best {
				best = j
				bestTxt = prev
			}
		}
		verdict := "nueva"
		if best >= 0.8 {
			verdict = "redundante"
		} else if best >= 0.5 {
			verdict = "parecida"
		}
		return fmt.Sprintf("Redundancia: %s (similitud %s). Más cercana: «%s»", verdict, mF(best), bestTxt), nil
	case 6:
		var out []string
		for _, s := range mSentences(p) {
			f := fold(s)
			if mDigitRe.MatchString(s) || strings.Contains(f, "decid") || strings.Contains(f, "aprob") || strings.Contains(f, "no se") || strings.Contains(f, "firma") {
				out = append(out, "• "+s)
			}
		}
		if len(out) == 0 {
			return "Sin hechos clave detectados (cifras, fechas o decisiones).", nil
		}
		return "Hechos clave:\n" + strings.Join(out, "\n"), nil
	case 7:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: punto 2 || a | b | c")
		}
		items := mParts(sides[1])
		ref := fold(sides[0])
		idx := -1
		if strings.Contains(ref, "ultimo") {
			idx = len(items) - 1
		} else if ns := mNums(ref); len(ns) > 0 {
			idx = int(ns[0]) - 1
		}
		if idx < 0 || idx >= len(items) {
			return "", fmt.Errorf("referencia fuera de la lista de %d elementos", len(items))
		}
		return fmt.Sprintf("Referencia resuelta [%d]: %s", idx+1, items[idx]), nil
	case 8:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: consulta || doc1 | doc2")
		}
		q := mWords(sides[0])
		docs := mParts(sides[1])
		type sc struct {
			i     int
			s     string
			score float64
		}
		var arr []sc
		for i, d := range docs {
			dw := mWords(d)
			score := 0.0
			for _, term := range q {
				tf := 0
				for _, w := range dw {
					if w == term {
						tf++
					}
				}
				if tf > 0 {
					score += float64(tf) / (float64(tf) + 1.2*(0.25+0.75*float64(len(dw))/20))
				}
			}
			arr = append(arr, sc{i, d, score})
		}
		sort.Slice(arr, func(a, b int) bool { return arr[a].score > arr[b].score })
		var b strings.Builder
		b.WriteString("Relevancia BM25 simplificada:")
		for _, a := range arr {
			fmt.Fprintf(&b, "\n[%d] %s — «%s»", a.i+1, mF(a.score), a.s)
		}
		return b.String(), nil
	case 9:
		parts := mParts(p)
		var b strings.Builder
		b.WriteString("Evidencia empaquetada:")
		for i, part := range parts {
			fmt.Fprintf(&b, "\n[%d] %s", i+1, part)
		}
		return b.String(), nil
	case 10:
		locales, _ := mKVNum(kv, "locales")
		llm, _ := mKVNum(kv, "llm")
		tokens, _ := mKVNum(kv, "tokens")
		total := locales + llm
		if total == 0 {
			return "", fmt.Errorf("formato: locales=18, llm=2, tokens=750")
		}
		return fmt.Sprintf("Sesión: %s%% resuelto local a 0 tokens (%s de %s), %s tokens gastados en modelo.", mF(100*locales/total), mF(locales), mF(total), mF(tokens)), nil
	// Familia 2
	case 11:
		idx := strings.LastIndex(p, "|")
		if idx <= 0 || idx >= len(p)-1 || p[idx-1] == '|' {
			return "", fmt.Errorf("formato: edad>=18 && saldo>100 | edad=25, saldo=300")
		}
		expr := strings.TrimSpace(p[:idx])
		vars := mKV(p[idx+1:])
		// OR de ANDs
		for _, orPart := range strings.Split(expr, "||") {
			okAll := true
			var detail []string
			for _, atom := range strings.Split(orPart, "&&") {
				m := mRuleAtomRe.FindStringSubmatch(strings.TrimSpace(atom))
				if m == nil {
					return "", fmt.Errorf("condición no entendida: %s", strings.TrimSpace(atom))
				}
				raw, exists := vars[fold(m[1])]
				if !exists {
					return "", fmt.Errorf("falta variable %s", m[1])
				}
				left, _ := mParseNum(raw)
				right, _ := mParseNum(m[3])
				ok := false
				switch m[2] {
				case ">=":
					ok = left >= right
				case "<=":
					ok = left <= right
				case ">":
					ok = left > right
				case "<":
					ok = left < right
				case "==":
					ok = left == right
				case "!=":
					ok = left != right
				}
				detail = append(detail, fmt.Sprintf("%s%s%s=%v", m[1], m[2], m[3], ok))
				if !ok {
					okAll = false
				}
			}
			if okAll {
				return "Reglas: VERDADERO (" + strings.Join(detail, ", ") + ")", nil
			}
		}
		return "Reglas: FALSO con los valores dados.", nil
	case 12:
		parts := mParts(p)
		var weights []float64
		type alt struct {
			name  string
			score float64
		}
		var alts []alt
		for _, part := range parts {
			if strings.HasPrefix(fold(part), "pesos=") {
				weights = mNums(strings.SplitN(part, "=", 2)[1])
				continue
			}
			kv2 := strings.SplitN(part, ":", 2)
			if len(kv2) < 2 {
				continue
			}
			vals := mNums(kv2[1])
			score := 0.0
			for i, v := range vals {
				w := 1.0
				if i < len(weights) {
					w = weights[i]
				}
				score += w * v
			}
			alts = append(alts, alt{strings.TrimSpace(kv2[0]), score})
		}
		if len(alts) == 0 {
			return "", fmt.Errorf("formato: pesos=0.6,0.4 | A:9,6 | B:7,10")
		}
		sort.Slice(alts, func(a, b int) bool { return alts[a].score > alts[b].score })
		var b strings.Builder
		b.WriteString("Matriz de decisión (mayor gana):")
		for _, a := range alts {
			fmt.Fprintf(&b, "\n• %s: %s", a.name, mF(a.score))
		}
		return b.String(), nil
	case 13:
		sides := strings.Split(p, "|")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: score>=80->Alto; default->Bajo | score=65")
		}
		vars := mKV(sides[1])
		for _, rule := range strings.Split(sides[0], ";") {
			kv2 := strings.SplitN(rule, "->", 2)
			if len(kv2) < 2 {
				continue
			}
			cond := strings.TrimSpace(kv2[0])
			cat := strings.TrimSpace(kv2[1])
			if fold(cond) == "default" {
				return "Clasificación: " + cat + " (regla por defecto)", nil
			}
			m := mTreeCondRe.FindStringSubmatch(cond)
			if m == nil {
				continue
			}
			left, _ := mParseNum(vars[fold(m[1])])
			right, _ := mParseNum(m[3])
			ok := false
			switch m[2] {
			case ">=":
				ok = left >= right
			case "<=":
				ok = left <= right
			case ">":
				ok = left > right
			case "<":
				ok = left < right
			case "==":
				ok = left == right
			}
			if ok {
				return "Clasificación: " + cat, nil
			}
		}
		return "Sin categoría: ninguna regla coincidió y no hay default.", nil
	case 14:
		sub, ok1 := mKVNum(kv, "subtotal")
		imp, ok2 := mKVNum(kv, "impuesto")
		tot, ok3 := mKVNum(kv, "total")
		if ok1 && ok2 && ok3 {
			diff := sub + imp - tot
			if math.Abs(diff) < 0.01 {
				return fmt.Sprintf("Consistente: %s + %s = %s ✓", mF(sub), mF(imp), mF(tot)), nil
			}
			return fmt.Sprintf("INCONSISTENTE: %s + %s = %s, pero total declarado %s (diferencia %s).", mF(sub), mF(imp), mF(sub+imp), mF(tot), mF(diff)), nil
		}
		return "", fmt.Errorf("formato: subtotal=100, impuesto=19, total=119")
	case 15:
		prob, err := mNeed(kv, "p", "probabilidad")
		if err != nil {
			return "", err
		}
		impacto, err := mNeed(kv, "impacto")
		if err != nil {
			return "", err
		}
		n := 1.0
		if v, ok := mKVNum(kv, "n"); ok {
			n = v
		}
		if prob > 1 {
			prob /= 100
		}
		return fmt.Sprintf("Riesgo esperado (P×I): %s. Probabilidad de al menos un evento en %s repeticiones: %s%%.", mF(prob*impacto), mF(n), mF(100*(1-math.Pow(1-prob, n)))), nil
	case 16:
		base, err := mNeed(kv, "base")
		if err != nil {
			return "", err
		}
		pes, _ := mKVNum(kv, "pesimista")
		opt, _ := mKVNum(kv, "optimista")
		return fmt.Sprintf("Escenarios sobre %s: pesimista %s (%s%%), base %s, optimista %s (+%s%%).", mF(base), mF(base*(1+pes/100)), mF(pes), mF(base), mF(base*(1+opt/100)), mF(opt)), nil
	case 17:
		total, err := mNeed(kv, "total")
		if err != nil {
			return "", err
		}
		type slot struct {
			name            string
			min, max, alloc float64
		}
		var slots []slot
		sumMin, sumMax := 0.0, 0.0
		for _, part := range mParts(p) {
			m := mConstraintRangeRe.FindStringSubmatch(part)
			if m == nil {
				continue
			}
			mn, _ := mParseNum(m[2])
			mx, _ := mParseNum(m[3])
			slots = append(slots, slot{strings.TrimSpace(m[1]), mn, mx, mn})
			sumMin += mn
			sumMax += mx
		}
		if len(slots) == 0 {
			return "", fmt.Errorf("formato: total=1000 | A:300..500 | B:400..700")
		}
		if total < sumMin {
			return fmt.Sprintf("Inviable: mínimos suman %s y el total es %s (déficit %s).", mF(sumMin), mF(total), mF(sumMin-total)), nil
		}
		extra := total - sumMin
		head := sumMax - sumMin
		var b strings.Builder
		fmt.Fprintf(&b, "Asignación de %s:", mF(total))
		for i := range slots {
			add := 0.0
			if head > 0 {
				add = extra * (slots[i].max - slots[i].min) / head
			}
			if add > slots[i].max-slots[i].min {
				add = slots[i].max - slots[i].min
			}
			slots[i].alloc += add
			fmt.Fprintf(&b, "\n• %s: %s (rango %s..%s)", slots[i].name, mF(slots[i].alloc), mF(slots[i].min), mF(slots[i].max))
		}
		if total > sumMax {
			fmt.Fprintf(&b, "\nSobrante sin asignar: %s (supera máximos).", mF(total-sumMax))
		}
		return b.String(), nil
	case 18:
		ns := mNums(p)
		if len(ns) < 3 {
			return "", fmt.Errorf("dame al menos 3 números")
		}
		mean, sd := mMean(ns), mSD(ns)
		var out []string
		for i, n := range ns {
			z := 0.0
			if sd > 0 {
				z = (n - mean) / sd
			}
			if math.Abs(z) > 1.5 {
				out = append(out, fmt.Sprintf("posición %d: %s (z=%s)", i+1, mF(n), mF(z)))
			}
		}
		if len(out) == 0 {
			return fmt.Sprintf("Sin anomalías (|z|≤1.5). Media %s, desviación %s.", mF(mean), mF(sd)), nil
		}
		return "Anomalías:\n• " + strings.Join(out, "\n• "), nil
	case 19:
		items := mParts(p)
		var b strings.Builder
		b.WriteString("Checklist:")
		for _, it := range items {
			fmt.Fprintf(&b, "\n- [ ] %s", it)
		}
		b.WriteString("\n- [ ] Verificar evidencia antes de cerrar")
		return b.String(), nil
	case 20:
		prior, err := mNeed(kv, "prior")
		if err != nil {
			return "", err
		}
		sens, err := mNeed(kv, "sensibilidad")
		if err != nil {
			return "", err
		}
		esp, err := mNeed(kv, "especificidad")
		if err != nil {
			return "", err
		}
		for _, v := range []*float64{&prior, &sens, &esp} {
			if *v > 1 {
				*v /= 100
			}
		}
		denom := sens*prior + (1-esp)*(1-prior)
		if denom <= 0 {
			return "", fmt.Errorf("denominador de Bayes debe ser mayor que cero")
		}
		post := sens * prior / denom
		return fmt.Sprintf("Bayes: probabilidad posterior tras positivo = %s%% (prior %s%%).", mF(100*post), mF(100*prior)), nil
	// Familia 3
	case 21:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: término || texto")
		}
		term := fold(strings.TrimSpace(sides[0]))
		var out []string
		for i, l := range mLines(sides[1]) {
			if strings.Contains(fold(l), term) {
				out = append(out, fmt.Sprintf("línea %d: %s", i+1, l))
			}
		}
		if len(out) == 0 {
			return "Sin coincidencias exactas de «" + strings.TrimSpace(sides[0]) + "».", nil
		}
		return "Coincidencias exactas:\n" + strings.Join(out, "\n"), nil
	case 22:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: término || palabra1 | palabra2")
		}
		term := fold(strings.TrimSpace(sides[0]))
		type sc struct {
			w string
			d int
		}
		var arr []sc
		for _, cand := range mParts(sides[1]) {
			arr = append(arr, sc{cand, mEdit(term, fold(cand))})
		}
		sort.Slice(arr, func(a, b int) bool { return arr[a].d < arr[b].d })
		var b strings.Builder
		b.WriteString("Cercanas por distancia de edición:")
		for _, a := range arr {
			fmt.Fprintf(&b, "\n• %s (distancia %d)", a.w, a.d)
		}
		return b.String(), nil
	case 23:
		docs := mParts(p)
		index := map[string][]int{}
		for i, d := range docs {
			seen := map[string]bool{}
			for _, w := range mWords(d) {
				if !mStop[w] && !seen[w] {
					seen[w] = true
					index[w] = append(index[w], i+1)
				}
			}
		}
		var terms []string
		for t := range index {
			terms = append(terms, t)
		}
		sort.Strings(terms)
		var b strings.Builder
		fmt.Fprintf(&b, "Índice invertido de %d documentos:", len(docs))
		for _, t := range terms {
			fmt.Fprintf(&b, "\n• %s → docs %v", t, index[t])
		}
		return b.String(), nil
	case 24:
		var out []string
		for _, l := range mLines(p) {
			if strings.HasPrefix(l, "#") {
				level := len(l) - len(strings.TrimLeft(l, "#"))
				out = append(out, fmt.Sprintf("%s%s", strings.Repeat("  ", level-1), strings.TrimSpace(strings.TrimLeft(l, "# "))))
			}
		}
		if len(out) == 0 {
			return "Sin encabezados Markdown (#).", nil
		}
		return "Secciones:\n" + strings.Join(out, "\n"), nil
	case 25:
		re := mCodeFenceRe
		ms := re.FindAllStringSubmatch(p, -1)
		if len(ms) == 0 {
			return "Sin bloques de código cercados (```).", nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d bloques de código:", len(ms))
		for i, m := range ms {
			lang := m[1]
			if lang == "" {
				lang = "(sin lenguaje)"
			}
			fmt.Fprintf(&b, "\n[%d] %s — %d líneas", i+1, lang, len(mLines(m[2])))
		}
		return b.String(), nil
	case 26:
		level := "ERROR"
		if v, ok := kv["nivel"]; ok {
			level = strings.ToUpper(v)
		}
		text := p
		if i := strings.Index(p, "|"); i >= 0 {
			text = p[i+1:]
		}
		var out []string
		counts := map[string]int{}
		for _, l := range mLines(text) {
			for _, lv := range []string{"ERROR", "WARN", "INFO", "DEBUG"} {
				if strings.Contains(strings.ToUpper(l), lv) {
					counts[lv]++
				}
			}
			if strings.Contains(strings.ToUpper(l), level) {
				out = append(out, l)
			}
		}
		return fmt.Sprintf("Logs: %v. Líneas %s (%d):\n%s", counts, level, len(out), strings.Join(out, "\n")), nil
	case 27:
		byMinute := map[string][]string{}
		byWord := map[string]int{}
		for _, l := range mLines(p) {
			if mins, ok := mClock(l); ok {
				key := mClockStr(mins)
				byMinute[key] = append(byMinute[key], l)
			}
			for _, w := range mWords(l) {
				if !mStop[w] && len(w) > 3 {
					byWord[w]++
				}
			}
		}
		var keys []string
		for k := range byMinute {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteString("Eventos correlacionados por minuto:")
		for _, k := range keys {
			fmt.Fprintf(&b, "\n• %s: %d evento(s)", k, len(byMinute[k]))
		}
		return b.String(), nil
	case 28:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: índice A || índice B")
		}
		set := func(s string) map[string]bool {
			out := map[string]bool{}
			for _, w := range mWords(s) {
				out[w] = true
			}
			return out
		}
		a, bset := set(sides[0]), set(sides[1])
		var onlyA, onlyB, common []string
		for w := range a {
			if bset[w] {
				common = append(common, w)
			} else {
				onlyA = append(onlyA, w)
			}
		}
		for w := range bset {
			if !a[w] {
				onlyB = append(onlyB, w)
			}
		}
		sort.Strings(onlyA)
		sort.Strings(onlyB)
		sort.Strings(common)
		return fmt.Sprintf("Índices: comunes %v; solo A %v; solo B %v; similitud %s.", common, onlyA, onlyB, mF(mJaccard(sides[0], sides[1]))), nil
	case 29:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: consulta || doc1 | doc2")
		}
		vec := func(s string) map[string]float64 {
			out := map[string]float64{}
			for _, w := range mWords(s) {
				out[w]++
			}
			return out
		}
		q := vec(sides[0])
		type sc struct {
			s     string
			score float64
		}
		var arr []sc
		for _, d := range mParts(sides[1]) {
			dv := vec(d)
			dot, nq, nd := 0.0, 0.0, 0.0
			for w, v := range q {
				nq += v * v
				dot += v * dv[w]
			}
			for _, v := range dv {
				nd += v * v
			}
			score := 0.0
			if nq > 0 && nd > 0 {
				score = dot / math.Sqrt(nq*nd)
			}
			arr = append(arr, sc{d, score})
		}
		sort.Slice(arr, func(a, b int) bool { return arr[a].score > arr[b].score })
		var b strings.Builder
		b.WriteString("Similitud coseno local:")
		for _, a := range arr {
			fmt.Fprintf(&b, "\n• %s — «%s»", mF(a.score), a.s)
		}
		return b.String(), nil
	case 30:
		var rows [][]string
		for _, l := range mLines(p) {
			if strings.HasPrefix(l, "|") {
				cells := strings.Split(strings.Trim(l, "|"), "|")
				for i := range cells {
					cells[i] = strings.TrimSpace(cells[i])
				}
				if len(cells) > 0 && !strings.HasPrefix(cells[0], "---") {
					rows = append(rows, cells)
				}
			}
		}
		if len(rows) == 0 {
			return "Sin tabla Markdown.", nil
		}
		return fmt.Sprintf("Tabla Markdown: encabezado %v, %d filas de datos, %d columnas.", rows[0], len(rows)-1, len(rows[0])), nil

	// Familia 4
	case 31:
		src := p
		if !strings.Contains(src, "package ") {
			src = "package main\n" + src
		}
		fset := token.NewFileSet()
		file, err := goparser.ParseFile(fset, "entrada.go", src, 0)
		if err != nil {
			return "", fmt.Errorf("Go no parsea: %v", err)
		}
		funcs, types := 0, 0
		ast.Inspect(file, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncDecl:
				funcs++
			case *ast.TypeSpec:
				types++
			}
			return true
		})
		return fmt.Sprintf("AST Go ligero: paquete %s, %d imports, %d funciones, %d tipos.", file.Name.Name, len(file.Imports), funcs, types), nil
	case 32:
		patterns := []struct {
			name string
			re   *regexp.Regexp
		}{
			{"clave tipo sk-", mSecretSkRe},
			{"token GitHub", mSecretGhRe},
			{"AWS access key", mSecretAwsRe},
			{"asignación de secreto", mSecretAssignRe},
			{"clave privada PEM", mSecretPemRe},
		}
		var out []string
		for i, l := range mLines(p) {
			for _, pat := range patterns {
				if pat.re.MatchString(l) {
					out = append(out, fmt.Sprintf("línea %d: posible %s (valor no mostrado)", i+1, pat.name))
				}
			}
		}
		if len(out) == 0 {
			return "Sin patrones de secreto conocidos. Esto no garantiza ausencia total.", nil
		}
		return "Posibles secretos (valores ocultos):\n• " + strings.Join(out, "\n• "), nil
	case 33:
		seen := map[string]int{}
		var keys, empty, dups []string
		for _, l := range mLines(p) {
			if strings.HasPrefix(l, "#") {
				continue
			}
			kv2 := strings.SplitN(l, "=", 2)
			if len(kv2) < 2 {
				continue
			}
			k := strings.TrimSpace(kv2[0])
			keys = append(keys, k)
			seen[k]++
			if seen[k] == 2 {
				dups = append(dups, k)
			}
			if strings.TrimSpace(kv2[1]) == "" {
				empty = append(empty, k)
			}
		}
		return fmt.Sprintf("Config .env: %d claves %v; vacías %v; duplicadas %v. Valores no mostrados.", len(keys), keys, empty, dups), nil
	case 34:
		staged, modified, untracked := 0, 0, 0
		for _, l := range strings.Split(p, "\n") {
			if len(l) < 2 {
				continue
			}
			x, y := l[0], l[1]
			if x == '?' && y == '?' {
				untracked++
				continue
			}
			if x != ' ' && x != '?' {
				staged++
			}
			if y != ' ' {
				modified++
			}
		}
		return fmt.Sprintf("Estado git (texto pegado, sin ejecutar shell): %d en stage, %d modificados sin stage, %d sin seguimiento.", staged, modified, untracked), nil
	case 35:
		lines := mLines(p)
		branches := 0
		maxLen := 0
		for _, l := range lines {
			f := fold(l)
			for _, kw := range []string{" if ", " for ", " while ", " case ", " && ", " || "} {
				branches += strings.Count(" "+f+" ", kw)
			}
			if len([]rune(l)) > maxLen {
				maxLen = len([]rune(l))
			}
		}
		return fmt.Sprintf("Complejidad aproximada: %d líneas, %d ramificaciones, línea más larga %d caracteres, puntaje %d.", len(lines), branches, maxLen, len(lines)/10+branches), nil
	case 36:
		re := mMdLinkRe
		ms := re.FindAllStringSubmatch(p, -1)
		if len(ms) == 0 {
			return "Sin enlaces Markdown.", nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%d enlaces:", len(ms))
		for _, m := range ms {
			target := m[2]
			kind := "externo"
			if !strings.HasPrefix(target, "http") {
				kind = "local"
				clean := filepath.Clean(target)
				if filepath.IsAbs(target) || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") || strings.Contains(target, "..") {
					kind = "local PELIGROSO (sale de la raíz)"
				} else if root != "" {
					rootAbs, err := filepath.EvalSymlinks(root)
					if err != nil {
						kind = "local no verificable"
					} else if targetAbs, err := filepath.EvalSymlinks(filepath.Join(rootAbs, clean)); err != nil {
						kind = "local no encontrado"
					} else if targetAbs != rootAbs && !strings.HasPrefix(targetAbs, rootAbs+string(os.PathSeparator)) {
						kind = "local PELIGROSO (symlink sale de la raíz)"
					} else {
						kind = "local existe"
					}
				}
			}
			fmt.Fprintf(&b, "\n• [%s](%s) — %s", m[1], target, kind)
		}
		return b.String(), nil
	case 37:
		var rows [][]string
		widths := []int{}
		for _, l := range mLines(p) {
			if !strings.HasPrefix(l, "|") {
				continue
			}
			cells := strings.Split(strings.Trim(l, "|"), "|")
			for i := range cells {
				cells[i] = strings.TrimSpace(cells[i])
			}
			if len(cells) > 0 && strings.HasPrefix(cells[0], "---") {
				continue
			}
			rows = append(rows, cells)
			for i, c := range cells {
				for len(widths) <= i {
					widths = append(widths, 0)
				}
				if len([]rune(c)) > widths[i] {
					widths[i] = len([]rune(c))
				}
			}
		}
		if len(rows) == 0 {
			return "", fmt.Errorf("dame una tabla Markdown")
		}
		var b strings.Builder
		for ri, row := range rows {
			b.WriteString("|")
			for i, c := range row {
				fmt.Fprintf(&b, " %-*s |", widths[i], c)
			}
			b.WriteString("\n")
			if ri == 0 {
				b.WriteString("|")
				for _, w := range widths {
					b.WriteString(strings.Repeat("-", w+2) + "|")
				}
				b.WriteString("\n")
			}
		}
		return strings.TrimSpace(b.String()), nil
	case 38:
		re := mEndpointRe
		ms := re.FindAllStringSubmatch(p, -1)
		seen := map[string]bool{}
		var out []string
		for _, m := range ms {
			key := strings.ToUpper(m[1]) + " " + m[2]
			if !seen[key] {
				seen[key] = true
				out = append(out, "• "+key)
			}
		}
		if len(out) == 0 {
			return "Sin endpoints detectados (método + ruta).", nil
		}
		return "Endpoints:\n" + strings.Join(out, "\n"), nil
	case 39:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: {json A} || {json B}")
		}
		parse := func(s string) (map[string]interface{}, error) {
			var m map[string]interface{}
			err := json.Unmarshal([]byte(strings.TrimSpace(s)), &m)
			return m, err
		}
		a, err := parse(sides[0])
		if err != nil {
			return "", fmt.Errorf("JSON A inválido: %v", err)
		}
		bmap, err := parse(sides[1])
		if err != nil {
			return "", fmt.Errorf("JSON B inválido: %v", err)
		}
		var onlyA, onlyB, typeDiff []string
		for k, v := range a {
			if bv, ok := bmap[k]; !ok {
				onlyA = append(onlyA, k)
			} else if fmt.Sprintf("%T", v) != fmt.Sprintf("%T", bv) {
				typeDiff = append(typeDiff, k)
			}
		}
		for k := range bmap {
			if _, ok := a[k]; !ok {
				onlyB = append(onlyB, k)
			}
		}
		sort.Strings(onlyA)
		sort.Strings(onlyB)
		sort.Strings(typeDiff)
		return fmt.Sprintf("Esquemas JSON: solo A %v; solo B %v; tipo distinto %v.", onlyA, onlyB, typeDiff), nil
	case 40:
		groups := map[string][]string{}
		order := []string{"feat", "fix", "docs", "refactor", "test", "chore", "otros"}
		known := map[string]bool{}
		for _, k := range order {
			known[k] = true
		}
		for _, l := range mLines(p) {
			m := mConvCommitRe.FindStringSubmatch(l)
			kind := "otros"
			msg := l
			if m != nil {
				kind = fold(m[1])
				msg = m[3]
			}
			if !known[kind] {
				kind = "otros"
			}
			groups[kind] = append(groups[kind], msg)
		}
		var b strings.Builder
		b.WriteString("Changelog convencional:")
		for _, kind := range order {
			if len(groups[kind]) > 0 {
				fmt.Fprintf(&b, "\n\n### %s", kind)
				for _, msg := range groups[kind] {
					fmt.Fprintf(&b, "\n- %s", msg)
				}
			}
		}
		return b.String(), nil
	// Familia 5
	case 41:
		window := 3
		if v, ok := mKVNum(kv, "ventana"); ok {
			window = int(v)
		}
		text := p
		if i := strings.Index(p, "|"); i >= 0 {
			text = p[i+1:]
		}
		ns := mNums(text)
		if len(ns) < window || window < 1 {
			return "", fmt.Errorf("serie más corta que la ventana")
		}
		var out []float64
		for i := window - 1; i < len(ns); i++ {
			out = append(out, mMean(ns[i-window+1:i+1]))
		}
		return fmt.Sprintf("Suavizado media móvil (ventana %d): %s", window, mJoinNums(out)), nil
	case 42:
		ns := mNums(p)
		if len(ns) < 2 {
			return "", fmt.Errorf("dame una serie de números")
		}
		half := len(ns) / 2
		first, second := mMean(ns[:half]), mMean(ns[half:])
		changes := 0
		for i := 2; i < len(ns); i++ {
			if (ns[i]-ns[i-1])*(ns[i-1]-ns[i-2]) < 0 {
				changes++
			}
		}
		trend := "estable"
		if second > first*1.05 {
			trend = "sube"
		} else if second < first*0.95 {
			trend = "baja"
		}
		cambioStr := "no aplica"
		if ns[0] != 0 {
			cambioStr = mF(100*(ns[len(ns)-1]-ns[0])/ns[0]) + "%"
		}
		return fmt.Sprintf("Tendencia: %s (primera mitad %s, segunda %s, cambio total %s, %d giros).", trend, mF(first), mF(second), cambioStr, changes), nil
	case 43:
		parts := mParts(p)
		if len(parts) < 2 {
			return "", fmt.Errorf("formato: x=1,2,3 | y=2,4,6")
		}
		p0 := strings.SplitN(parts[0], "=", 2)
		p1 := strings.SplitN(parts[1], "=", 2)
		if len(p0) < 2 || len(p1) < 2 {
			return "", fmt.Errorf("formato: x=1,2,3 | y=2,4,6")
		}
		xs := mNums(p0[1])
		ys := mNums(p1[1])
		if len(xs) != len(ys) || len(xs) < 2 {
			return "", fmt.Errorf("x e y deben tener igual cantidad (≥2)")
		}
		mx, my := mMean(xs), mMean(ys)
		num, dx, dy := 0.0, 0.0, 0.0
		for i := range xs {
			num += (xs[i] - mx) * (ys[i] - my)
			dx += (xs[i] - mx) * (xs[i] - mx)
			dy += (ys[i] - my) * (ys[i] - my)
		}
		if dx == 0 {
			return "", fmt.Errorf("x sin variación")
		}
		slope := num / dx
		intercept := my - slope*mx
		r := 0.0
		if dx > 0 && dy > 0 {
			r = num / math.Sqrt(dx*dy)
		}
		out := fmt.Sprintf("Regresión: y = %s·x + %s; correlación r=%s.", mF(slope), mF(intercept), mF(r))
		if v, ok := mKVNum(kv, "predecir"); ok {
			out += fmt.Sprintf(" Predicción a x=%s: %s.", mF(v), mF(slope*v+intercept))
		}
		return out, nil
	case 44:
		ns := mNums(p)
		if len(ns) == 0 {
			return "", fmt.Errorf("dame números")
		}
		s := mSorted(ns)
		min, max, mean, sd := s[0], s[len(s)-1], mMean(ns), mSD(ns)
		var mm, z []float64
		for _, n := range ns {
			v := 0.0
			if max > min {
				v = (n - min) / (max - min)
			}
			mm = append(mm, v)
			zv := 0.0
			if sd > 0 {
				zv = (n - mean) / sd
			}
			z = append(z, zv)
		}
		return fmt.Sprintf("Min-max 0..1: %s\nPuntajes z: %s", mJoinNums(mm), mJoinNums(z)), nil
	case 45:
		lines := mLines(p)
		if len(lines) < 2 {
			return "", fmt.Errorf("dame CSV con encabezado")
		}
		totals := map[string]float64{}
		counts := map[string]int{}
		for _, l := range lines[1:] {
			cells := strings.Split(l, ",")
			if len(cells) < 2 {
				continue
			}
			v, ok := mParseNum(strings.TrimSpace(cells[1]))
			if !ok {
				continue
			}
			k := strings.TrimSpace(cells[0])
			totals[k] += v
			counts[k]++
		}
		var keys []string
		for k := range totals {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteString("Pivot (suma por grupo):")
		for _, k := range keys {
			fmt.Fprintf(&b, "\n• %s: %s (%d filas)", k, mF(totals[k]), counts[k])
		}
		return b.String(), nil
	case 46:
		lines := mLines(p)
		var out []string
		for i := 0; i < len(lines); i++ {
			for j := i + 1; j < len(lines); j++ {
				sim := mJaccard(lines[i], lines[j])
				if sim >= 0.6 {
					out = append(out, fmt.Sprintf("«%s» ≈ «%s» (%s)", lines[i], lines[j], mF(sim)))
				}
			}
		}
		if len(out) == 0 {
			return "Sin duplicados aproximados (similitud ≥0.6).", nil
		}
		return "Duplicados aproximados:\n• " + strings.Join(out, "\n• "), nil
	case 47:
		bins := 5
		if v, ok := mKVNum(kv, "bins"); ok {
			bins = int(v)
		}
		text := p
		if i := strings.Index(p, "|"); i >= 0 {
			text = p[i+1:]
		}
		ns := mNums(text)
		if len(ns) == 0 {
			return "", fmt.Errorf("dame números")
		}
		if bins < 1 || bins > 100 {
			return "", fmt.Errorf("bins debe estar entre 1 y 100")
		}
		s := mSorted(ns)
		min, max := s[0], s[len(s)-1]
		width := (max - min) / float64(bins)
		if width == 0 {
			width = 1
		}
		counts := make([]int, bins)
		for _, n := range ns {
			idx := int((n - min) / width)
			if idx >= bins {
				idx = bins - 1
			}
			counts[idx]++
		}
		var b strings.Builder
		b.WriteString("Histograma ASCII:")
		for i, c := range counts {
			fmt.Fprintf(&b, "\n%s..%s | %s %d", mF(min+float64(i)*width), mF(min+float64(i+1)*width), strings.Repeat("█", c), c)
		}
		return b.String(), nil
	case 48:
		ns := mNums(p)
		if len(ns) < 2 {
			return "", fmt.Errorf("dame al menos 2 números")
		}
		mean, sd := mMean(ns), mSD(ns)
		margin := 1.96 * sd / math.Sqrt(float64(len(ns)))
		return fmt.Sprintf("Media %s, IC 95%% aprox: [%s, %s] (n=%d, desviación %s).", mF(mean), mF(mean-margin), mF(mean+margin), len(ns), mF(sd)), nil
	case 49:
		ns := mNums(p)
		if len(ns) < 2 {
			return "", fmt.Errorf("formato: latitud, longitud decimales")
		}
		dms := func(v float64, pos, neg string) string {
			hemi := pos
			if v < 0 {
				hemi = neg
				v = -v
			}
			d := int(v)
			mf := (v - float64(d)) * 60
			mi := int(mf)
			sec := (mf - float64(mi)) * 60
			return fmt.Sprintf("%d°%d'%.1f\"%s", d, mi, sec, hemi)
		}
		return fmt.Sprintf("Coordenadas: %s, %s (decimal %s, %s).", dms(ns[0], "N", "S"), dms(ns[1], "E", "W"), mF(ns[0]), mF(ns[1])), nil
	case 50:
		x0, err := mNeed(kv, "x0")
		if err != nil {
			return "", err
		}
		y0, err := mNeed(kv, "y0")
		if err != nil {
			return "", err
		}
		x1, err := mNeed(kv, "x1")
		if err != nil {
			return "", err
		}
		y1, err := mNeed(kv, "y1")
		if err != nil {
			return "", err
		}
		x, err := mNeed(kv, "x")
		if err != nil {
			return "", err
		}
		if x1 == x0 {
			return "", fmt.Errorf("x0 y x1 no pueden ser iguales")
		}
		return fmt.Sprintf("Interpolación lineal a x=%s: y=%s.", mF(x), mF(y0+(y1-y0)*(x-x0)/(x1-x0))), nil
	// Familia 6
	case 51:
		top := mTopWords(p, 10)
		var out []string
		for _, t := range top {
			out = append(out, fmt.Sprintf("%s (%d)", t[0], t[1]))
		}
		return "Términos frecuentes: " + strings.Join(out, ", "), nil
	case 52:
		var long, passive []string
		for _, s := range mSentences(p) {
			if len(mWords(s)) > 25 {
				long = append(long, s)
			}
			if mPassiveVoiceRe.MatchString(s) {
				passive = append(passive, s)
			}
		}
		return fmt.Sprintf("Frases largas (>25 palabras): %d. Posible voz pasiva: %d.%s", len(long), len(passive), func() string {
			if len(passive) > 0 {
				return "\n• " + strings.Join(passive, "\n• ")
			}
			return ""
		}()), nil
	case 53:
		var out []string
		n := 0
		for _, l := range mLines(p) {
			if strings.HasPrefix(l, "#") {
				n++
				out = append(out, fmt.Sprintf("%d. %s", n, strings.TrimSpace(strings.TrimLeft(l, "# "))))
			}
		}
		if len(out) == 0 {
			for _, s := range mSentences(p) {
				n++
				out = append(out, fmt.Sprintf("%d. %s", n, s))
			}
		}
		return "Índice automático:\n" + strings.Join(out, "\n"), nil
	case 54:
		cited := map[string]bool{}
		for _, m := range mBracketRefRe.FindAllStringSubmatch(p, -1) {
			cited[m[1]] = true
		}
		refs := map[string]bool{}
		inRefs := false
		for _, l := range mLines(p) {
			if strings.Contains(fold(l), "referencias") {
				inRefs = true
				continue
			}
			if inRefs {
				if m := mBracketRefRe.FindStringSubmatch(l); m != nil {
					refs[m[1]] = true
				}
			}
		}
		var missing []string
		for c := range cited {
			if !refs[c] {
				missing = append(missing, "["+c+"]")
			}
		}
		sort.Strings(missing)
		authors := mAuthorYearRe.FindAllString(p, -1)
		return fmt.Sprintf("Citas numéricas usadas: %d; sin referencia en la lista: %v. Citas autor-año detectadas: %v.", len(cited), missing, authors), nil
	case 55:
		var out []string
		for _, entry := range strings.Split(p, ";") {
			f := strings.Split(entry, "|")
			if len(f) < 3 {
				continue
			}
			ref := fmt.Sprintf("%s (%s). %s.", strings.TrimSpace(f[0]), strings.TrimSpace(f[1]), strings.TrimSpace(f[2]))
			if len(f) > 3 {
				ref += " " + strings.TrimSpace(f[3]) + "."
			}
			out = append(out, ref)
		}
		if len(out) == 0 {
			return "", fmt.Errorf("formato: Autor|Año|Título|Fuente")
		}
		return "Bibliografía:\n" + strings.Join(out, "\n"), nil
	case 56:
		s := mHTMLTagRe.ReplaceAllString(p, "")
		s = mUTMRe.ReplaceAllString(s, "$1")
		s = mMultiNLRe.ReplaceAllString(s, "\n\n")
		return "Markdown limpio:\n" + strings.TrimSpace(s), nil
	case 57:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: borrador A || borrador B")
		}
		stats := func(s string) (int, int) { return len(mWords(s)), len(mSentences(s)) }
		wa, sa := stats(sides[0])
		wb, sb := stats(sides[1])
		return fmt.Sprintf("Borradores: A %d palabras/%d frases; B %d palabras/%d frases; similitud %s.", wa, sa, wb, sb, mF(mJaccard(sides[0], sides[1]))), nil
	case 58:
		var out []string
		for _, l := range mLines(p) {
			if strings.Contains(l, ":") {
				f := strings.SplitN(l, ":", 2)
				out = append(out, fmt.Sprintf("• **%s**: %s", strings.TrimSpace(f[0]), strings.TrimSpace(f[1])))
			}
		}
		if len(out) == 0 {
			for _, t := range mTopWords(p, 10) {
				out = append(out, fmt.Sprintf("• **%s** (definir; aparece %d veces)", t[0], t[1]))
			}
		}
		sort.Strings(out)
		return "Glosario:\n" + strings.Join(out, "\n"), nil
	case 59:
		sents := mSentences(p)
		var facts, decisions []string
		for _, s := range sents {
			if mDigitRe.MatchString(s) {
				facts = append(facts, s)
			}
			if strings.Contains(fold(s), "decid") {
				decisions = append(decisions, s)
			}
		}
		first := ""
		if len(sents) > 0 {
			first = sents[0]
		}
		return fmt.Sprintf("Resumen ejecutivo estructurado:\n• Idea central: %s\n• Cifras: %s\n• Decisiones: %s", first, strings.Join(facts, "; "), strings.Join(decisions, "; ")), nil
	case 60:
		total := 0
		words := mWords(p)
		for _, w := range words {
			groups := 0
			prevVowel := false
			for _, r := range w {
				v := strings.ContainsRune("aeiouáéíóúü", r)
				if v && !prevVowel {
					groups++
				}
				prevVowel = v
			}
			if groups == 0 {
				groups = 1
			}
			total += groups
		}
		avg := 0.0
		if len(words) > 0 {
			avg = float64(total) / float64(len(words))
		}
		return fmt.Sprintf("Sílabas estimadas: %d en %d palabras (promedio %s por palabra).", total, len(words), mF(avg)), nil

	// Familia 7
	case 61:
		start, ok := mClock(kv["inicio"])
		if !ok {
			start = 8 * 60
		}
		var b strings.Builder
		b.WriteString("Bloques de tiempo:")
		cur := start
		for _, part := range mParts(p) {
			if strings.HasPrefix(fold(part), "inicio=") {
				continue
			}
			f := strings.SplitN(part, ":", 2)
			if len(f) < 2 {
				continue
			}
			dur, _ := mParseNum(strings.TrimSpace(f[1]))
			fmt.Fprintf(&b, "\n• %s–%s %s (%s min)", mClockStr(cur), mClockStr(cur+int(dur)), strings.TrimSpace(f[0]), mF(dur))
			cur += int(dur)
		}
		return b.String(), nil
	case 62:
		type ev struct {
			name     string
			from, to int
		}
		var evs []ev
		for _, part := range mParts(p) {
			ms := mTimeRangeRe.FindStringSubmatch(part)
			if ms == nil {
				continue
			}
			from, _ := mClock(ms[1])
			to, _ := mClock(ms[2])
			name := strings.TrimSpace(regexp.MustCompile(`\d{1,2}:\d{2}\s*-\s*\d{1,2}:\d{2}`).ReplaceAllString(part, ""))
			evs = append(evs, ev{name, from, to})
		}
		var out []string
		for i := 0; i < len(evs); i++ {
			for j := i + 1; j < len(evs); j++ {
				if evs[i].from < evs[j].to && evs[j].from < evs[i].to {
					out = append(out, fmt.Sprintf("%s choca con %s", evs[i].name, evs[j].name))
				}
			}
		}
		if len(out) == 0 {
			return "Sin conflictos de agenda.", nil
		}
		return "Conflictos:\n• " + strings.Join(out, "\n• "), nil
	case 63:
		from, ok1 := mDate(kv["desde"])
		to, ok2 := mDate(kv["hasta"])
		if !ok1 {
			from = time.Now().UTC().Truncate(24 * time.Hour)
		}
		if !ok2 {
			if t, ok := mDate(p); ok {
				to = t
			} else {
				return "", fmt.Errorf("formato: desde=2026-12-15, hasta=2026-12-25")
			}
		}
		days := int(to.Sub(from).Hours() / 24)
		return fmt.Sprintf("Cuenta regresiva: %d días de %s a %s.", days, from.Format("2006-01-02"), to.Format("2006-01-02")), nil
	case 64:
		start, ok := mDate(kv["inicio"])
		if !ok {
			return "", fmt.Errorf("formato: inicio=2026-12-15, cada=7, veces=4")
		}
		every := 7.0
		if v, ok := mKVNum(kv, "cada"); ok {
			every = v
		}
		times := 4.0
		if v, ok := mKVNum(kv, "veces"); ok {
			times = v
		}
		nTimes := int(times)
		if nTimes < 1 || nTimes > 365 {
			return "", fmt.Errorf("veces debe estar entre 1 y 365")
		}
		var out []string
		for i := 0; i < nTimes; i++ {
			out = append(out, start.AddDate(0, 0, int(every)*i).Format("2006-01-02"))
		}
		return "Recurrencias: " + strings.Join(out, ", "), nil
	case 65:
		ns := mNums(p)
		if len(ns) == 0 { // x/. sequence
			for _, r := range p {
				if r == 'x' || r == 'X' {
					ns = append(ns, 1)
				} else if r == '.' {
					ns = append(ns, 0)
				}
			}
		}
		if len(ns) == 0 {
			return "", fmt.Errorf("formato: 1,1,0,1 o xx.x")
		}
		cur, maxRun, done := 0, 0, 0
		for _, n := range ns {
			if n > 0 {
				cur++
				done++
				if cur > maxRun {
					maxRun = cur
				}
			} else {
				cur = 0
			}
		}
		return fmt.Sprintf("Racha: actual %d, máxima %d, cumplimiento %s%% (%d de %d).", cur, maxRun, mF(100*float64(done)/float64(len(ns))), done, len(ns)), nil
	case 66:
		from, ok1 := mClock(kv["inicio"])
		to, ok2 := mClock(kv["fin"])
		if !ok1 || !ok2 {
			return "", fmt.Errorf("formato: inicio=08:00, fin=17:00, pausa=60")
		}
		pause := 0.0
		if v, ok := mKVNum(kv, "pausa"); ok {
			pause = v
		}
		gross := to - from
		if gross < 0 {
			gross += 1440
		}
		net := float64(gross) - pause
		return fmt.Sprintf("Horas efectivas: %s h (%s min netos; jornada %s min menos pausa %s).", mF(net/60), mF(net), mF(float64(gross)), mF(pause)), nil
	case 67:
		f := strings.Fields(p)
		if len(f) != 5 {
			return "", fmt.Errorf("cron de 5 campos: minuto hora día mes día-semana")
		}
		desc := func(v, unit string) string {
			if v == "*" {
				return "cada " + unit
			}
			if strings.Contains(v, "/") {
				return "cada " + strings.Split(v, "/")[1] + " " + unit + "s"
			}
			return unit + " " + v
		}
		return fmt.Sprintf("Cron «%s»: %s, %s, %s, %s, %s (0=domingo).", p, desc(f[0], "minuto"), desc(f[1], "hora"), desc(f[2], "día del mes"), desc(f[3], "mes"), desc(f[4], "día de semana")), nil
	case 68:
		hours, err := mNeed(kv, "horas")
		if err != nil {
			return "", err
		}
		if hours <= 0 {
			return "", fmt.Errorf("horas debe ser mayor que cero")
		}
		startStr := kv["inicio"]
		start, ok := mDate(startStr)
		if !ok {
			return "", fmt.Errorf("formato: inicio=2026-12-15 08:00, horas=24")
		}
		if mins, ok2 := mClock(startStr); ok2 {
			start = start.Add(time.Duration(mins) * time.Minute)
		}
		deadline := start.Add(time.Duration(hours*60) * time.Minute)
		out := fmt.Sprintf("Ventana SLA: vence %s (inicio %s + %s h).", deadline.Format("2006-01-02 15:04"), start.Format("2006-01-02 15:04"), mF(hours))
		if nowStr, ok := kv["ahora"]; ok {
			if now, ok2 := mDate(nowStr); ok2 {
				if mins, ok3 := mClock(nowStr); ok3 {
					now = now.Add(time.Duration(mins) * time.Minute)
				}
				elapsed := now.Sub(start).Hours()
				out += fmt.Sprintf(" Consumido %s%%, quedan %s h.", mF(100*elapsed/hours), mF(hours-elapsed))
			}
		}
		return out, nil
	case 69:
		birth, ok := mDate(kv["nacimiento"])
		if !ok {
			return "", fmt.Errorf("formato: nacimiento=1990-05-10, hasta=2026-12-15")
		}
		until, ok := mDate(kv["hasta"])
		if !ok {
			until = time.Now().UTC()
		}
		years := until.Year() - birth.Year()
		anniv := time.Date(until.Year(), birth.Month(), birth.Day(), 0, 0, 0, 0, time.UTC)
		if until.Before(anniv) {
			years--
			anniv = anniv.AddDate(-1, 0, 0)
		}
		days := int(until.Sub(anniv).Hours() / 24)
		return fmt.Sprintf("Edad exacta: %d años y %d días (al %s).", years, days, until.Format("2006-01-02")), nil
	case 70:
		value, err := mNeed(kv, "valor")
		if err != nil {
			return "", err
		}
		factors := map[string]float64{"segundos": 1, "segundo": 1, "minutos": 60, "minuto": 60, "horas": 3600, "hora": 3600, "dias": 86400, "dia": 86400, "semanas": 604800, "semana": 604800}
		from, ok1 := factors[fold(kv["desde"])]
		to, ok2 := factors[fold(kv["hasta"])]
		if !ok1 || !ok2 {
			return "", fmt.Errorf("unidades: segundos, minutos, horas, dias, semanas")
		}
		return fmt.Sprintf("%s %s = %s %s.", mF(value), kv["desde"], mF(value*from/to), kv["hasta"]), nil
	// Familia 8
	case 71:
		amount, err := mNeed(kv, "monto")
		if err != nil {
			return "", err
		}
		rate, err := mNeed(kv, "tasa")
		if err != nil {
			return "", err
		}
		months, err := mNeed(kv, "meses")
		if err != nil {
			return "", err
		}
		if months <= 0 {
			return "", fmt.Errorf("meses debe ser mayor que cero")
		}
		r := rate / 100
		payment := amount / months
		if r > 0 {
			payment = amount * r / (1 - math.Pow(1+r, -months))
		}
		return fmt.Sprintf("Cuota mensual: %s. Total pagado %s, intereses %s.", mF(payment), mF(payment*months), mF(payment*months-amount)), nil
	case 72:
		goal, err := mNeed(kv, "meta")
		if err != nil {
			return "", err
		}
		initial, _ := mKVNum(kv, "inicial")
		aporte, err := mNeed(kv, "aporte")
		if err != nil {
			return "", err
		}
		rate := 0.0
		if v, ok := mKVNum(kv, "tasa"); ok {
			rate = v / 100
		}
		balance, months := initial, 0
		for balance < goal && months < 1200 {
			balance = balance*(1+rate) + aporte
			months++
		}
		if months >= 1200 {
			return "Meta no alcanzada en 100 años con ese aporte/tasa.", nil
		}
		return fmt.Sprintf("Ahorro: meta alcanzada en %d meses con saldo %s.", months, mF(balance)), nil
	case 73:
		base, err := mNeed(kv, "base")
		if err != nil {
			return "", err
		}
		iva, _ := mKVNum(kv, "iva")
		ret, _ := mKVNum(kv, "retencion")
		return fmt.Sprintf("Base %s + IVA %s%% (%s) = %s; retención %s%% (%s); neto a pagar %s.", mF(base), mF(iva), mF(base*iva/100), mF(base*(1+iva/100)), mF(ret), mF(base*ret/100), mF(base*(1+iva/100-ret/100))), nil
	case 74:
		total, err := mNeed(kv, "total")
		if err != nil {
			return "", err
		}
		people, err := mNeed(kv, "personas")
		if err != nil {
			return "", err
		}
		if people <= 0 {
			return "", fmt.Errorf("personas debe ser positivo")
		}
		return fmt.Sprintf("División: %s por persona (%d personas, total %s).", mF(total/people), int(people), mF(total)), nil
	case 75:
		amount, err := mNeed(kv, "monto")
		if err != nil {
			return "", err
		}
		rate, err := mNeed(kv, "tasa")
		if err != nil {
			return "", err
		}
		if rate == 0 {
			return "", fmt.Errorf("tasa no puede ser cero")
		}
		return fmt.Sprintf("Conversión a tasa fija %s: %s × tasa = %s; inverso %s.", mF(rate), mF(amount), mF(amount*rate), mF(amount/rate)), nil
	case 76:
		cost, err := mNeed(kv, "costo")
		if err != nil {
			return "", err
		}
		residual, _ := mKVNum(kv, "residual")
		life, err := mNeed(kv, "vida")
		if err != nil {
			return "", err
		}
		if life <= 0 {
			return "", fmt.Errorf("vida debe ser mayor que cero")
		}
		years, _ := mKVNum(kv, "anos")
		annual := (cost - residual) / life
		book := cost - annual*years
		if book < residual {
			book = residual
		}
		return fmt.Sprintf("Depreciación lineal: %s/año; valor en libros tras %s años: %s.", mF(annual), mF(years), mF(book)), nil
	case 77:
		fixed, err := mNeed(kv, "fijos")
		if err != nil {
			return "", err
		}
		price, err := mNeed(kv, "precio")
		if err != nil {
			return "", err
		}
		variable, err := mNeed(kv, "variable")
		if err != nil {
			return "", err
		}
		if price <= variable {
			return "Sin punto de equilibrio: precio ≤ costo variable.", nil
		}
		units := fixed / (price - variable)
		return fmt.Sprintf("Punto de equilibrio: %s unidades (ingresos %s).", mF(units), mF(units*price)), nil
	case 78:
		amount, err := mNeed(kv, "monto")
		if err != nil {
			return "", err
		}
		years, err := mNeed(kv, "anos")
		if err != nil {
			return "", err
		}
		infl, err := mNeed(kv, "inflacion")
		if err != nil {
			return "", err
		}
		factor := math.Pow(1+infl/100, years)
		return fmt.Sprintf("Inflación: %s en %s años equivaldrán a %s nominales; poder adquisitivo futuro de hoy: %s.", mF(amount), mF(years), mF(amount*factor), mF(amount/factor)), nil
	case 79:
		price, err := mNeed(kv, "precio")
		if err != nil {
			return "", err
		}
		rest := p
		if loc := mDescuentosRe.FindStringIndex(p); loc != nil {
			rest = p[loc[0]:]
		}
		discounts := mNums(rest)
		final := price
		for _, d := range discounts {
			final *= 1 - d/100
		}
		return fmt.Sprintf("Descuentos encadenados %v: precio final %s (ahorro %s).", discounts, mF(final), mF(price-final)), nil
	case 80:
		initial, err := mNeed(kv, "inicial")
		if err != nil {
			return "", err
		}
		if initial <= 0 {
			return "", fmt.Errorf("inicial debe ser mayor que cero")
		}
		final, err := mNeed(kv, "final")
		if err != nil {
			return "", err
		}
		years := 1.0
		if v, ok := mKVNum(kv, "anos"); ok {
			years = v
		}
		if years <= 0 {
			return "", fmt.Errorf("anos debe ser mayor que cero")
		}
		total := 100 * (final/initial - 1)
		cagr := 100 * (math.Pow(final/initial, 1/years) - 1)
		return fmt.Sprintf("Rentabilidad: total %s%%, anual compuesta (CAGR) %s%% en %s años.", mF(total), mF(cagr), mF(years)), nil
	// Familia 9 (referencia, no médico)
	case 81:
		dist, err := mNeed(kv, "distancia")
		if err != nil {
			return "", err
		}
		if dist <= 0 {
			return "", fmt.Errorf("distancia debe ser mayor que cero")
		}
		mins, err := mNeed(kv, "tiempo")
		if err != nil {
			return "", err
		}
		if mins <= 0 {
			return "", fmt.Errorf("tiempo debe ser mayor que cero")
		}
		return fmt.Sprintf("Ritmo: %s min/km; velocidad %s km/h. (Referencia deportiva, no médico.)", mF(mins/dist), mF(dist/(mins/60))), nil
	case 82:
		sets, err := mNeed(kv, "series")
		if err != nil {
			return "", err
		}
		reps, err := mNeed(kv, "repeticiones")
		if err != nil {
			return "", err
		}
		weight, err := mNeed(kv, "peso")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Volumen de carga: %s kg totales; 1RM estimado (Epley) %s kg.", mF(sets*reps*weight), mF(weight*(1+reps/30))), nil
	case 83:
		weight, err := mNeed(kv, "peso")
		if err != nil {
			return "", err
		}
		activity, _ := mKVNum(kv, "actividad")
		return fmt.Sprintf("Hidratación base de referencia: %s ml/día (35 ml/kg) + %s ml por actividad. No es consejo médico.", mF(weight*35), mF(activity*10)), nil
	case 84:
		cal, err := mNeed(kv, "calorias")
		if err != nil {
			return "", err
		}
		prot, _ := mKVNum(kv, "proteina")
		carb, _ := mKVNum(kv, "carbohidratos")
		fat, _ := mKVNum(kv, "grasa")
		return fmt.Sprintf("Macros de %s kcal: proteína %s g, carbohidratos %s g, grasa %s g.", mF(cal), mF(cal*prot/100/4), mF(cal*carb/100/4), mF(cal*fat/100/9)), nil
	case 85:
		age, err := mNeed(kv, "edad")
		if err != nil {
			return "", err
		}
		fcmax := 220 - age
		return fmt.Sprintf("FC máxima estimada %s lpm. Zonas: Z2 %s–%s, Z3 %s–%s, Z4 %s–%s. Referencia, no médico.", mF(fcmax), mF(fcmax*0.6), mF(fcmax*0.7), mF(fcmax*0.7), mF(fcmax*0.8), mF(fcmax*0.8), mF(fcmax*0.9)), nil
	case 86:
		wake, ok := mClock(kv["despertar"])
		if !ok {
			return "", fmt.Errorf("formato: despertar=06:00")
		}
		var out []string
		for cycles := 6; cycles >= 4; cycles-- {
			out = append(out, fmt.Sprintf("%d ciclos: dormir %s", cycles, mClockStr(wake-cycles*90-15)))
		}
		return "Ciclos de sueño de 90 min (+15 min para dormirse): " + strings.Join(out, "; ") + ".", nil
	case 87:
		weight, err := mNeed(kv, "peso")
		if err != nil {
			return "", err
		}
		height, err := mNeed(kv, "altura")
		if err != nil {
			return "", err
		}
		if height <= 0 {
			return "", fmt.Errorf("altura debe ser mayor que cero")
		}
		if height > 3 {
			height /= 100
		}
		bmi := weight / (height * height)
		cat := "rango de referencia"
		if bmi < 18.5 {
			cat = "bajo peso (referencia)"
		} else if bmi >= 30 {
			cat = "obesidad (referencia)"
		} else if bmi >= 25 {
			cat = "sobrepeso (referencia)"
		}
		return fmt.Sprintf("IMC de referencia: %s (%s). No es diagnóstico.", mF(bmi), cat), nil
	case 88:
		weight, err := mNeed(kv, "peso")
		if err != nil {
			return "", err
		}
		height, err := mNeed(kv, "altura")
		if err != nil {
			return "", err
		}
		age, err := mNeed(kv, "edad")
		if err != nil {
			return "", err
		}
		if height < 3 {
			height *= 100
		}
		bmr := 10*weight + 6.25*height - 5*age + 5
		if strings.HasPrefix(fold(kv["sexo"]), "mujer") {
			bmr -= 161
		}
		activity := 1.2
		if v, ok := mKVNum(kv, "actividad"); ok {
			activity = v
		}
		return fmt.Sprintf("Gasto energético (Mifflin): basal %s kcal/día, total estimado %s kcal/día.", mF(bmr), mF(bmr*activity)), nil
	case 89:
		waist, err := mNeed(kv, "cintura")
		if err != nil {
			return "", err
		}
		neck, err := mNeed(kv, "cuello")
		if err != nil {
			return "", err
		}
		height, err := mNeed(kv, "altura")
		if err != nil {
			return "", err
		}
		if waist <= neck {
			return "", fmt.Errorf("cintura debe superar cuello")
		}
		bf := 495/(1.0324-0.19077*math.Log10(waist-neck)+0.15456*math.Log10(height)) - 450
		if strings.HasPrefix(fold(kv["sexo"]), "mujer") {
			hip, _ := mKVNum(kv, "cadera")
			if hip == 0 {
				return "", fmt.Errorf("para mujer falta cadera")
			}
			bf = 495/(1.29579-0.35004*math.Log10(waist+hip-neck)+0.22100*math.Log10(height)) - 450
		}
		return fmt.Sprintf("Porcentaje de grasa de referencia (Marina): %s%%. No es diagnóstico.", mF(bf)), nil
	case 90:
		met, err := mNeed(kv, "met")
		if err != nil {
			return "", err
		}
		weight, err := mNeed(kv, "peso")
		if err != nil {
			return "", err
		}
		mins, err := mNeed(kv, "minutos")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Calorías por actividad (MET): %s kcal en %s min.", mF(met*3.5*weight/200*mins), mF(mins)), nil

	// Familia 10
	case 91:
		dist, err := mNeed(kv, "distancia")
		if err != nil {
			return "", err
		}
		speed, err := mNeed(kv, "velocidad")
		if err != nil {
			return "", err
		}
		if speed <= 0 {
			return "", fmt.Errorf("velocidad debe ser mayor que cero")
		}
		hours := dist / speed
		out := fmt.Sprintf("ETA: %s h (%s min) para %s km a %s km/h.", mF(hours), mF(hours*60), mF(dist), mF(speed))
		if dep, ok := mClock(kv["salida"]); ok {
			out += fmt.Sprintf(" Llegada aprox %s.", mClockStr(dep+int(hours*60)))
		}
		return out, nil
	case 92:
		dist, err := mNeed(kv, "distancia")
		if err != nil {
			return "", err
		}
		cons, err := mNeed(kv, "consumo")
		if err != nil {
			return "", err
		}
		price, _ := mKVNum(kv, "precio")
		liters := dist * cons / 100
		return fmt.Sprintf("Combustible: %s litros para %s km; costo %s.", mF(liters), mF(dist), mF(liters*price)), nil
	case 93:
		days := 1
		if v, ok := mKVNum(kv, "dias"); ok {
			days = int(v)
		}
		if days < 1 || days > 365 {
			return "", fmt.Errorf("dias debe estar entre 1 y 365")
		}
		var places []string
		for _, part := range mParts(p) {
			if !strings.HasPrefix(fold(part), "dias=") {
				places = append(places, part)
			}
		}
		if len(places) == 0 {
			return "", fmt.Errorf("formato: dias=3 | lugar1 | lugar2")
		}
		var b strings.Builder
		b.WriteString("Itinerario:")
		for d := 0; d < days; d++ {
			var today []string
			for i, pl := range places {
				if i%days == d {
					today = append(today, pl)
				}
			}
			fmt.Fprintf(&b, "\n• Día %d: %s", d+1, strings.Join(today, ", "))
		}
		return b.String(), nil
	case 94:
		limit, _ := mKVNum(kv, "limite")
		total := 0.0
		var items []string
		for _, part := range mParts(p) {
			if strings.HasPrefix(fold(part), "limite=") {
				continue
			}
			f := strings.SplitN(part, ":", 2)
			if len(f) < 2 {
				continue
			}
			w, _ := mParseNum(strings.TrimSpace(f[1]))
			total += w
			items = append(items, fmt.Sprintf("%s %s kg", strings.TrimSpace(f[0]), mF(w)))
		}
		out := fmt.Sprintf("Equipaje total: %s kg (%s).", mF(total), strings.Join(items, ", "))
		if limit > 0 {
			if total > limit {
				out += fmt.Sprintf(" SOBREPESO de %s kg sobre límite %s.", mF(total-limit), mF(limit))
			} else {
				out += fmt.Sprintf(" Dentro del límite %s (quedan %s kg).", mF(limit), mF(limit-total))
			}
		}
		return out, nil
	case 95:
		value, err := mNeed(kv, "valor")
		if err != nil {
			return "", err
		}
		conv := map[string]map[string]float64{
			"cm":       {"pulgadas": 0.393701, "metros": 0.01, "pies": 0.0328084},
			"pulgadas": {"cm": 2.54}, "metros": {"pies": 3.28084, "cm": 100}, "kg": {"libras": 2.20462}, "libras": {"kg": 0.453592},
		}
		from, to := fold(kv["desde"]), fold(kv["hasta"])
		factor, ok := conv[from][to]
		if !ok {
			return "", fmt.Errorf("conversión no soportada: %s a %s (cm/pulgadas/metros/pies/kg/libras)", from, to)
		}
		return fmt.Sprintf("%s %s = %s %s.", mF(value), from, mF(value*factor), to), nil
	case 96:
		days, err := mNeed(kv, "dias")
		if err != nil {
			return "", err
		}
		if days <= 0 {
			return "", fmt.Errorf("dias debe ser mayor que cero")
		}
		people := 1.0
		if v, ok := mKVNum(kv, "personas"); ok {
			people = v
		}
		if people <= 0 {
			return "", fmt.Errorf("personas debe ser mayor que cero")
		}
		transport, _ := mKVNum(kv, "transporte")
		lodging, _ := mKVNum(kv, "hospedaje")
		food, _ := mKVNum(kv, "comida")
		acts, _ := mKVNum(kv, "actividades")
		total := transport + days*(lodging+food+acts)
		return fmt.Sprintf("Presupuesto de viaje: total %s; por persona %s; por día %s.", mF(total), mF(total/people), mF(total/days)), nil
	case 97:
		days := 1.0
		if v, ok := mKVNum(kv, "dias"); ok {
			days = v
		}
		items := []string{"documentos", "cargador", "medicinas personales", fmt.Sprintf("%s mudas de ropa", mF(math.Ceil(days))), "artículos de aseo"}
		if strings.Contains(fold(kv["clima"]), "lluvia") {
			items = append(items, "impermeable o paraguas", "calzado que seque rápido")
		}
		if strings.Contains(fold(kv["clima"]), "frio") {
			items = append(items, "abrigo", "gorro")
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Lista de equipaje para %s (%s días):", kv["destino"], mF(days))
		for _, it := range items {
			fmt.Fprintf(&b, "\n- [ ] %s", it)
		}
		return b.String(), nil
	case 98:
		capacity, err := mNeed(kv, "capacidad")
		if err != nil {
			return "", err
		}
		if capacity <= 0 {
			return "", fmt.Errorf("capacidad debe ser mayor que cero")
		}
		passengers, _ := mKVNum(kv, "pasajeros")
		pWeight := 75.0
		if v, ok := mKVNum(kv, "peso_pasajero"); ok {
			pWeight = v
		}
		cargo, _ := mKVNum(kv, "carga")
		used := passengers*pWeight + cargo
		verdict := "dentro de capacidad"
		if used > capacity {
			verdict = "SOBRECARGA"
		}
		return fmt.Sprintf("Carga del vehículo: %s de %s kg (%s%%), quedan %s kg — %s.", mF(used), mF(capacity), mF(100*used/capacity), mF(capacity-used), verdict), nil
	case 99:
		totalKm, totalLiters := 0.0, 0.0
		var lines []string
		for _, part := range mParts(p) {
			f := strings.SplitN(part, ":", 2)
			if len(f) < 2 {
				continue
			}
			ns := mNums(f[1])
			if len(ns) < 2 {
				continue
			}
			if ns[1] <= 0 {
				return "", fmt.Errorf("litros debe ser mayor que cero para %s", strings.TrimSpace(f[0]))
			}
			totalKm += ns[0]
			totalLiters += ns[1]
			lines = append(lines, fmt.Sprintf("%s: %s km/L", strings.TrimSpace(f[0]), mF(ns[0]/ns[1])))
		}
		if totalLiters <= 0 {
			return "", fmt.Errorf("formato: A:300,24 | B:200,20 (km,litros)")
		}
		return fmt.Sprintf("Rendimiento flota: %s km/L global (%s).", mF(totalKm/totalLiters), strings.Join(lines, "; ")), nil
	case 100:
		base, _ := mKVNum(kv, "base")
		km, err := mNeed(kv, "km")
		if err != nil {
			return "", err
		}
		perKm, _ := mKVNum(kv, "tarifa_km")
		mins, _ := mKVNum(kv, "minutos")
		perMin, _ := mKVNum(kv, "tarifa_minuto")
		return fmt.Sprintf("Tarifa del trayecto: %s (base %s + %s km×%s + %s min×%s).", mF(base+km*perKm+mins*perMin), mF(base), mF(km), mF(perKm), mF(mins), mF(perMin)), nil
	// Familia 11
	case 101:
		var b strings.Builder
		b.WriteString("Tarjetas Leitner (caja 1, repasar hoy; si aciertas sube de caja):")
		for _, part := range mParts(p) {
			f := strings.SplitN(part, "=", 2)
			if len(f) < 2 {
				continue
			}
			fmt.Fprintf(&b, "\n• [%s] → %s", strings.TrimSpace(f[0]), strings.TrimSpace(f[1]))
		}
		return b.String(), nil
	case 102:
		days, err := mNeed(kv, "dias")
		if err != nil {
			return "", err
		}
		stability := 10.0
		if v, ok := mKVNum(kv, "estabilidad"); ok {
			stability = v
		}
		if stability <= 0 {
			return "", fmt.Errorf("estabilidad debe ser mayor que cero")
		}
		retention := math.Exp(-days / stability)
		return fmt.Sprintf("Retención estimada: %s%% tras %s días. Repasar cuando baje de 90%%: a los %s días.", mF(100*retention), mF(days), mF(-stability*math.Log(0.9))), nil
	case 103:
		words := mWords(p)
		uniq := map[string]int{}
		for _, w := range words {
			uniq[w]++
		}
		hapax := 0
		for _, c := range uniq {
			if c == 1 {
				hapax++
			}
		}
		ratio := 0.0
		if len(words) > 0 {
			ratio = float64(len(uniq)) / float64(len(words))
		}
		return fmt.Sprintf("Vocabulario: %d palabras, %d únicas (riqueza %s), %d aparecen una sola vez.", len(words), len(uniq), mF(ratio), hapax), nil
	case 104:
		parts := mParts(p)
		topic := "tema"
		var subs []string
		for _, part := range parts {
			if strings.HasPrefix(fold(part), "tema=") {
				topic = strings.TrimSpace(strings.SplitN(part, "=", 2)[1])
			} else {
				subs = append(subs, part)
			}
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Esquema de estudio — %s:", topic)
		for i, s := range subs {
			fmt.Fprintf(&b, "\n%d. %s\n   - Leer y resumir\n   - Preguntas de repaso\n   - Ejemplo aplicado", i+1, s)
		}
		return b.String(), nil
	case 105:
		current, err := mNeed(kv, "actual")
		if err != nil {
			return "", err
		}
		goal, err := mNeed(kv, "meta")
		if err != nil {
			return "", err
		}
		start, _ := mKVNum(kv, "inicio")
		pct := 0.0
		if goal != start {
			pct = 100 * (current - start) / (goal - start)
		}
		return fmt.Sprintf("Progreso: %s%% (%s de %s; faltan %s).", mF(pct), mF(current), mF(goal), mF(goal-current)), nil
	case 106:
		var out []string
		for _, s := range mSentences(p) {
			m := mIsAreRe.FindStringSubmatch(s)
			if m != nil {
				out = append(out, fmt.Sprintf("P: ¿Qué %s %s?\nR: %s", m[2], strings.TrimSpace(m[1]), strings.TrimSpace(m[3])))
			}
		}
		if len(out) == 0 {
			return "Sin definiciones «X es Y» detectadas.", nil
		}
		return "Preguntas desde definiciones:\n" + strings.Join(out, "\n"), nil
	case 107:
		sides := strings.Split(p, "||")
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: sé: a,b || quiero: a,c")
		}
		clean := func(s string) map[string]bool {
			out := map[string]bool{}
			if i := strings.Index(s, ":"); i >= 0 {
				s = s[i+1:]
			}
			for _, w := range strings.Split(s, ",") {
				out[fold(strings.TrimSpace(w))] = true
			}
			return out
		}
		know, want := clean(sides[0]), clean(sides[1])
		var gap, have []string
		for w := range want {
			if know[w] {
				have = append(have, w)
			} else {
				gap = append(gap, w)
			}
		}
		sort.Strings(gap)
		sort.Strings(have)
		return fmt.Sprintf("Dominio: ya tienes %v; brecha por aprender %v.", have, gap), nil
	case 108:
		parts := mParts(p)
		if len(parts) < 2 {
			return "", fmt.Errorf("formato: notas=4,5,3 | pesos=30%%,40%%,30%%")
		}
		p0 := strings.SplitN(parts[0], "=", 2)
		p1 := strings.SplitN(parts[1], "=", 2)
		if len(p0) < 2 || len(p1) < 2 {
			return "", fmt.Errorf("formato: notas=4,5,3 | pesos=30%%,40%%,30%%")
		}
		grades := mNums(p0[1])
		weights := mNums(p1[1])
		if len(grades) == 0 || len(grades) != len(weights) {
			return "", fmt.Errorf("notas y pesos deben coincidir en cantidad")
		}
		totalW, acc := 0.0, 0.0
		for i := range grades {
			acc += grades[i] * weights[i]
			totalW += weights[i]
		}
		if totalW == 0 {
			return "", fmt.Errorf("pesos en cero")
		}
		return fmt.Sprintf("Nota ponderada: %s (pesos suman %s%%).", mF(acc/totalW), mF(totalW)), nil
	case 109:
		seen := map[string]bool{}
		groups := map[string][]string{}
		for _, l := range mLines(p) {
			if seen[l] {
				continue
			}
			seen[l] = true
			kind := "otros"
			if strings.Contains(l, "zenodo.org") {
				kind = "Zenodo"
			} else if strings.Contains(l, "doi.org") {
				kind = "DOI"
			} else if strings.HasPrefix(l, "http") {
				kind = "web"
			}
			groups[kind] = append(groups[kind], l)
		}
		var kinds []string
		for k := range groups {
			kinds = append(kinds, k)
		}
		sort.Strings(kinds)
		var b strings.Builder
		b.WriteString("Fuentes organizadas (sin duplicados):")
		for _, k := range kinds {
			fmt.Fprintf(&b, "\n%s:", k)
			for _, l := range groups[k] {
				fmt.Fprintf(&b, "\n• %s", l)
			}
		}
		return b.String(), nil
	case 110:
		var out []string
		for _, part := range mParts(p) {
			f := strings.SplitN(part, "=", 2)
			if len(f) < 2 {
				continue
			}
			out = append(out, strings.TrimSpace(f[0])+"\t"+strings.TrimSpace(f[1]))
		}
		if len(out) == 0 {
			return "", fmt.Errorf("formato: término=definición | término=definición")
		}
		return "Flashcards TSV (Anki):\n" + strings.Join(out, "\n"), nil
	// Familia 12
	case 111:
		if root == "" {
			return "Permisos: sin raíz autorizada no inspecciono rutas (falla cerrada).", nil
		}
		target := strings.TrimSpace(p)
		clean := filepath.Clean(target)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			return "Permisos: ruta rechazada por salir de la raíz autorizada.", nil
		}
		rootAbs, err := filepath.EvalSymlinks(root)
		if err != nil {
			return "Permisos: raíz autorizada no resoluble (falla cerrada).", nil
		}
		targetAbs, err := filepath.EvalSymlinks(filepath.Join(rootAbs, clean))
		if err != nil {
			return fmt.Sprintf("Permisos: %s no existe dentro de la raíz autorizada.", clean), nil
		}
		if targetAbs != rootAbs && !strings.HasPrefix(targetAbs, rootAbs+string(os.PathSeparator)) {
			return "Permisos: ruta rechazada por salir de la raíz autorizada (symlink).", nil
		}
		info, err := os.Stat(targetAbs)
		if err != nil {
			return fmt.Sprintf("Permisos: %s no existe dentro de la raíz autorizada.", clean), nil
		}
		return fmt.Sprintf("Permisos de %s: modo %s, %d bytes, directorio=%v.", clean, info.Mode().String(), info.Size(), info.IsDir()), nil
	case 112:
		text := kv["texto"]
		expected := fold(kv["esperado"])
		if text != "" {
			sum := sha256.Sum256([]byte(text))
			got := hex.EncodeToString(sum[:])
			verdict := "sin esperado para comparar"
			if expected != "" {
				if got == expected {
					verdict = "COINCIDE ✓"
				} else {
					verdict = "NO coincide ✗"
				}
			}
			return fmt.Sprintf("SHA-256: %s — %s.", got, verdict), nil
		}
		var out []string
		for _, l := range mLines(p) {
			f := strings.Split(l, "|")
			if len(f) >= 2 {
				h := strings.TrimSpace(f[len(f)-1])
				ok := mHexHashRe.MatchString(h)
				out = append(out, fmt.Sprintf("%s: hash %s", strings.TrimSpace(f[0]), map[bool]string{true: "con formato válido", false: "FORMATO INVÁLIDO"}[ok]))
			}
		}
		if len(out) == 0 {
			return "", fmt.Errorf("formato: texto=hola | esperado=<sha256>")
		}
		return "Auditoría de hashes:\n• " + strings.Join(out, "\n• "), nil
	case 113:
		s := mScriptTagRe.ReplaceAllString(p, "")
		s = mHTMLTagRe.ReplaceAllString(s, "")
		var b strings.Builder
		removed := 0
		for _, r := range s {
			if unicode.IsControl(r) && r != '\n' {
				removed++
				continue
			}
			b.WriteRune(r)
		}
		clean := mMultiSpaceRe.ReplaceAllString(b.String(), " ")
		return fmt.Sprintf("Texto sanitizado (%d controles eliminados): %s", removed, strings.TrimSpace(clean)), nil
	case 114:
		limit, err := mNeed(kv, "limite")
		if err != nil {
			return "", err
		}
		window := 60.0
		if v, ok := mKVNum(kv, "ventana"); ok {
			window = v
		}
		eventsRaw := kv["eventos"]
		if m := mEventsRe.FindStringSubmatch(p); m != nil {
			eventsRaw = m[1]
		}
		events := mNums(eventsRaw)
		sort.Float64s(events)
		maxInWindow := 0
		for i, t := range events {
			count := 0
			for _, u := range events[i:] {
				if u-t < window {
					count++
				}
			}
			if count > maxInWindow {
				maxInWindow = count
			}
		}
		verdict := "dentro del límite"
		if float64(maxInWindow) > limit {
			verdict = "LÍMITE SUPERADO"
		}
		return fmt.Sprintf("Rate limit: máximo %d eventos en ventana de %s s (límite %s) — %s.", maxInWindow, mF(window), mF(limit), verdict), nil
	case 115:
		event := kv["evento"]
		if event == "" {
			event = p
		}
		when := kv["fecha"]
		if when == "" {
			when = time.Now().UTC().Format(time.RFC3339)
		}
		prev := kv["prev"]
		sum := sha256.Sum256([]byte(prev + "|" + when + "|" + event))
		record := map[string]string{"ts": when, "evento": event, "prev": prev, "hash": hex.EncodeToString(sum[:])}
		raw, _ := json.Marshal(record)
		return "Registro de auditoría JSONL:\n" + string(raw), nil
	case 116:
		failures, err := mNeed(kv, "fallos")
		if err != nil {
			return "", err
		}
		threshold := 5.0
		if v, ok := mKVNum(kv, "umbral"); ok {
			threshold = v
		}
		successes, _ := mKVNum(kv, "exitos")
		state := "cerrado (flujo normal)"
		if failures >= threshold && successes == 0 {
			state = "ABIERTO (rechaza y espera)"
		} else if failures >= threshold {
			state = "semiabierto (probando recuperación)"
		}
		return fmt.Sprintf("Circuit breaker: %s (fallos %s, umbral %s, éxitos %s).", state, mF(failures), mF(threshold), mF(successes)), nil
	case 117:
		sides := strings.SplitN(p, "|", 2)
		if len(sides) < 2 {
			return "", fmt.Errorf("formato: requeridos=a,b | {json}")
		}
		reqRaw := strings.TrimSpace(sides[0])
		if strings.HasPrefix(fold(reqRaw), "requeridos=") {
			if eq := strings.Index(reqRaw, "="); eq >= 0 {
				reqRaw = reqRaw[eq+1:]
			}
		}
		required := strings.Split(strings.TrimSpace(reqRaw), ",")
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(strings.TrimSpace(sides[1])), &obj); err != nil {
			return "", fmt.Errorf("respuesta no es JSON válido: %v", err)
		}
		var missing []string
		for _, k := range required {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			if _, ok := obj[k]; !ok {
				missing = append(missing, k)
			}
		}
		if len(missing) > 0 {
			return fmt.Sprintf("Estructura incompleta: faltan %v.", missing), nil
		}
		return "Estructura de respuesta válida: todos los campos requeridos presentes.", nil
	case 118:
		type entry struct {
			Name string `json:"nombre"`
			Size string `json:"tamano"`
			Hash string `json:"hash"`
		}
		var entries []entry
		total := 0.0
		var hashes []string
		for _, l := range mLines(p) {
			f := strings.Split(l, "|")
			if len(f) < 3 {
				continue
			}
			size, _ := mParseNum(strings.TrimSpace(f[1]))
			total += size
			h := strings.TrimSpace(f[2])
			hashes = append(hashes, h)
			entries = append(entries, entry{strings.TrimSpace(f[0]), strings.TrimSpace(f[1]), h})
		}
		if len(entries) == 0 {
			return "", fmt.Errorf("formato por línea: nombre|tamaño|hash")
		}
		rootSum := sha256.Sum256([]byte(strings.Join(hashes, "")))
		raw, _ := json.MarshalIndent(map[string]interface{}{"archivos": entries, "total_bytes": total, "hash_raiz": hex.EncodeToString(rootSum[:])}, "", "  ")
		return "Manifiesto de respaldo:\n" + string(raw), nil
	case 119:
		return fmt.Sprintf("Entorno Go: %s, %s/%s, %d CPUs, binario stdlib sin shell. Sin leer secretos del entorno.", runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU()), nil
	case 120:
		f := fold(p)
		var findings []string
		checks := []struct{ bad, msg string }{
			{"shell=true", "shell habilitado: riesgo alto"},
			{"cookies=true", "cookies de sesión: riesgo de baneo/fuga"},
			{"secretos=true", "secretos en texto: rotar y sacar del repo"},
			{"http=true", "HTTP sin cifrar"},
			{"permisos=abierto", "permisos abiertos: usar allowlist"},
			{"ssrf=false", "sin anti-SSRF"},
		}
		for _, c := range checks {
			if strings.Contains(f, c.bad) {
				findings = append(findings, c.msg)
			}
		}
		if len(findings) == 0 {
			return "Política de seguridad: sin hallazgos en los controles declarados (shell/cookies/secretos/HTTPS/permisos).", nil
		}
		return "Hallazgos de política:\n• " + strings.Join(findings, "\n• "), nil
	}
	return "", fmt.Errorf("herramienta maestra %d no implementada", id)
}
