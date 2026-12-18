package agent

// Diagnóstico y limpieza segura del OPPO Reno7 (ColorOS) en
// lenguaje natural, a 0 tokens: «mi Reno7 está lento», «limpieza
// segura para mi reno 7», «se me llena el almacenamiento del
// Reno7», «la batería del Reno7 dura poco», «Chase se muere en
// Termux con ColorOS». Chase no borra nada del teléfono por su
// cuenta (sin root no puede, y no debe): entrega la guía paso a
// paso segura, con diagnóstico primero y los frenos claros —
// caché sí, datos de app no; respaldo verificado antes de borrar
// fotos; nada de apps «limpiadoras». Guía larga en
// docs/termux-reno7-coloros.md.

import "strings"

func reno7Answer(msg string) (Reply, bool) {
	low := normLow(msg)
	esReno := strings.Contains(low, "reno7") || strings.Contains(low, "reno 7") ||
		strings.Contains(low, "reno-7")
	esColorOS := strings.Contains(low, "coloros") || strings.Contains(low, "color os")
	if !esReno && !esColorOS {
		return Reply{}, false
	}
	// Solo diagnóstico/limpieza/batería/Termux: «¿cuánto cuesta el
	// Reno7?» o «¿qué opinas del Reno7?» no se secuestran.
	intencion := contieneAlguna(low,
		"diagnostico", "diagnostica", "revisa", "arregla", "guia", "paso a paso",
		"limpieza", "limpia", "limpiar", "lento", "lenta", "se traba", "se congela",
		"almacenamiento", "espacio", "lleno", "llena", "memoria llena",
		"bateria", "descarga", "calienta", "calor", "se apaga",
		"se cierra", "se muere", "mata", "termux", "wake-lock", "wake lock",
		"segundo plano", "optimizacion")
	if !intencion {
		return Reply{}, false
	}
	// ColorOS sin Reno7 solo entra si es del frente Chase/Termux
	// o batería/limpieza; un «ColorOS 14 novedades» va a la web.
	if !esReno && !contieneAlguna(low, "termux", "chase", "bateria", "limpieza", "limpia", "diagnostico") {
		return Reply{}, false
	}

	quiereLimpieza := contieneAlguna(low, "limpieza", "limpia", "limpiar", "almacenamiento", "espacio", "lleno", "llena", "memoria llena")
	quiereBateria := contieneAlguna(low, "bateria", "descarga", "calienta", "calor", "se apaga", "lento", "lenta")
	quiereTermux := contieneAlguna(low, "termux", "chase", "se cierra", "se muere", "mata", "wake-lock", "wake lock", "segundo plano", "optimizacion")
	general := contieneAlguna(low, "diagnostico", "diagnostica", "guia", "paso a paso") ||
		(!quiereLimpieza && !quiereBateria && !quiereTermux)
	if general {
		quiereLimpieza, quiereBateria, quiereTermux = true, true, true
	}

	var b strings.Builder
	b.WriteString("📱 Reno7 / ColorOS — diagnóstico y limpieza segura, paso a paso. Yo no borro nada de tu teléfono: te guío y tú confirmas cada borrado.\n")
	b.WriteString("\n**Primero, diagnóstico (2 minutos, sin borrar nada)**\n")
	b.WriteString("1. Ajustes → Almacenamiento: anota cuánto espacio libre queda y qué categoría ocupa más. Meta sana: dejar libre el 10–15 % del total.\n")
	b.WriteString("2. Ajustes → Batería: mira qué app gastó más en 24 h. Si una app que casi no usas va primera, esa es la sospechosa.\n")
	b.WriteString("3. Nota si se calienta sin jugar ni cargar, y en Ajustes → Acerca del dispositivo, tu versión de ColorOS.\n")

	if quiereLimpieza {
		b.WriteString("\n**Limpieza segura, en este orden**\n")
		b.WriteString("1. Respaldo primero: verifica que tus fotos y documentos estén en la nube o en el PC (abre una foto desde la nube, no basta ver el icono) antes de borrar cualquier copia local.\n")
		b.WriteString("2. Vacía papeleras: Fotos → Papelera y Archivos → Papelera. Revisa Descargas y borra instaladores (.apk) y archivos repetidos, uno a uno.\n")
		b.WriteString("3. WhatsApp → Ajustes → Almacenamiento y datos → Administrar almacenamiento: entra a los chats que más pesan y borra videos grandes que ya no necesitas. No borres el chat entero sin revisar.\n")
		b.WriteString("4. Desinstala apps que no usas hace meses (Ajustes → Aplicaciones). En las apps grandes que sí usas, usa «Borrar caché».\n")
		b.WriteString("5. Nunca «Borrar datos/almacenamiento» de una app sin saber: cierra tu sesión y puede perder ajustes y archivos locales. Caché sí, datos no.\n")
		b.WriteString("6. Nada de apps «limpiadoras» ni «aceleradores de RAM»: gastan batería, meten publicidad y ColorOS ya trae su gestión. Tampoco borres carpetas Android/data a mano.\n")
		b.WriteString("7. Reinicia el teléfono, actualiza ColorOS y las apps, y vuelve a medir el espacio libre: si no llegaste al 10 %, dime qué categoría sigue mandando.\n")
	}
	if quiereBateria {
		b.WriteString("\n**Batería, lentitud y calor**\n")
		b.WriteString("1. Si una app encabeza el gasto sin usarla: actualízala; si sigue, desinstálala o restringe su actividad en segundo plano (mantén presionado su icono → Información de la app → Uso de batería).\n")
		b.WriteString("2. Pantalla: brillo automático y tiempo de apagado corto; es el gasto más grande en un Reno7.\n")
		b.WriteString("3. Si se calienta cargando, quita la funda y no lo cargues bajo la almohada ni al sol. Si la batería está hinchada, huele raro o el teléfono se apaga solo con carga: deja de cargarlo y ve a servicio técnico, eso no se arregla con ajustes.\n")
		b.WriteString("4. Lentitud con espacio libre de sobra: reinicia, actualiza ColorOS y revisa si empezó tras instalar una app; esa app es la primera candidata a salir.\n")
	}
	if quiereTermux {
		b.WriteString("\n**Que ColorOS no mate a Chase en Termux**\n")
		b.WriteString("1. Arranca Chase con `chase-arranque` (lo deja el instalador de Termux): pide el wake-lock y baja los límites de memoria/Wasm a perfil celular. Para soltarlo al cerrar, el mismo arranque hace `termux-wake-unlock`.\n")
		b.WriteString("2. Mantén presionado el icono de Termux → Información de la app → Uso de batería → permite la actividad en segundo plano / sin restricción (el nombre exacto varía según tu versión de ColorOS).\n")
		b.WriteString("3. Ajustes → Aplicaciones → Inicio automático → activa Termux, y excluye Termux del ahorro de batería si ColorOS te lo ofrece.\n")
		b.WriteString("4. En la pantalla de apps recientes, bloquea Termux con el candado y no uses «limpiar todo» deslizándola: eso la mata aunque tenga wake-lock.\n")
		b.WriteString("5. Opcional, arranque al encender: instala Termux:Boot (F-Droid), ábrelo una vez y reinstala con `CHASE_TERMUX_BOOT=1` el comando de Termux. Honesto: aun así ColorOS puede matar Termux; presencia 24/7 garantizada sigue siendo un equipo encendido en casa.\n")
	}
	b.WriteString("\nDime los tres datos del diagnóstico —espacio libre, app que más batería gastó y si se calienta— y te digo el siguiente paso exacto para tu caso. Guía completa: docs/termux-reno7-coloros.md")
	return Reply{Text: b.String(), Route: "reno7-guia"}, true
}

func contieneAlguna(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
