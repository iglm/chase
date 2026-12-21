# Chase 0.35 — /model acepta el número pelado

Fallo vivo del 2026-12-20: /model listó 44 modelos de la API y Lucas respondió solo «42» (kimi-k3.1-pro); Chase le había dicho «/model <número>» y el número pelado quedó sin reclamar. Causa raíz: la elección pendiente que reclama el número pelado solo la guardaba la frase «cambia de modelo» y la lista de proveedores, no /model directo.

Reparación: toda lista de modelos (general, filtrada, por precio y auxiliar por clase) guarda la elección pendiente de la sesión que la pidió, válida 10 minutos. El turno siguiente acepta el número pelado como modelo diario, «fuerte 42» como modelo fuerte y el ID exacto pelado, aplicando en vivo y guardando en chase.env sin reiniciar, con confirmación. Sin lista pendiente un número suelto sigue siendo conversación, otra sesión no reclama la elección ajena y un número fuera de rango dice el rango sin cambiar nada. El pie de la lista ahora dice que vale responder solo el número. Regresión exacta /model → 42, más fuerte, ID exacto, fuera de rango, no-secuestro y aislamiento por sesión.

Instaladores e ISO no se tocan: siguen en espera de la palabra de Lucas («no lo hagas aun»).
