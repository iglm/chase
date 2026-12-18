// Package androidplan: diagnóstico y plan Reno7.
package androidplan
import "fmt"
type Estado struct{TotalGB,OcupadoGB,RAMVirtualGB float64}
type Paso struct{Titulo,Ruta,Verificacion string;Confirmado,Verificado bool}
func Diagnosticar(e Estado)string{libre:=e.TotalGB-e.OcupadoGB;real:=libre-e.RAMVirtualGB;meta:=e.TotalGB*0.20;faltan:=meta-real;if faltan<0{faltan=0}
return fmt.Sprintf("Libre %.1f GB; descontando RAM virtual %.1f GB, libre real %.1f GB. Meta 20%% libre %.1f GB; faltan %.1f GB. RAM virtual recomendada +2 GB o apagada.",libre,e.RAMVirtualGB,real,meta,faltan)}
func Plan()[]Paso{return []Paso{
{"Liberar espacio a 85-90 GB","Ajustes > Almacenamiento; WhatsApp > Administrar almacenamiento","Ocupado <=90 GB leído en ajustes",false,false},
{"RAM virtual +2 o apagada","Ajustes > Acerca del dispositivo > RAM > RAM expandida","Reiniciar y usar 2-3 días sin recargas",false,false},
{"Animaciones 0,5x","Opciones de desarrollador, tres escalas","Abrir/volver sin espera teatral",false,false},
{"Pantalla 90 Hz fija","Ajustes > Pantalla y brillo > Frecuencia de actualización > Alta","Scroll parejo",false,false},
{"Frenar inicios en tandas de 5","Ajustes > Aplicaciones > Inicio automático","Notificaciones WhatsApp/banco intactas",false,false},
{"Deshabilitar lista verde","Ajustes > Aplicaciones > app > Deshabilitar","Reversible con Habilitar; rojo intocable",false,false},
}}
