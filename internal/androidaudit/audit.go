// Package androidaudit: auditoría solo lectura almacenamiento Android.
package androidaudit
import("crypto/sha256";"encoding/hex";"fmt";"io";"os";"path/filepath";"sort";"strings";"time")
type Hallazgo struct{Ruta string;Bytes int64;Motivo string}
type Informe struct{Gigantes []Hallazgo;Duplicados [][]Hallazgo;Viejas []Hallazgo;Cache []Hallazgo;Liberable int64}
func Auditar(raiz string,ahora time.Time)(Informe,error){var inf Informe;porTam:=map[int64][]Hallazgo{}
err:=filepath.WalkDir(raiz,func(p string,d os.DirEntry,e error)error{if e!=nil{return nil};if d.IsDir(){return nil};fi,er:=d.Info();if er!=nil{return nil};h:=Hallazgo{p,fi.Size(),""}
if fi.Size()>=100<<20{h.Motivo="gigante >=100 MB";inf.Gigantes=append(inf.Gigantes,h)}
if strings.Contains(p,"/Download")&&ahora.Sub(fi.ModTime())>90*24*time.Hour{h.Motivo="descarga >90 días";inf.Viejas=append(inf.Viejas,h);inf.Liberable+=fi.Size()}
low:=strings.ToLower(p);if strings.Contains(low,"whatsapp")||strings.Contains(low,"telegram"){if strings.Contains(low,"cache")||strings.Contains(low,".thumb"){h.Motivo="caché mensajería";inf.Cache=append(inf.Cache,h);inf.Liberable+=fi.Size()}}
porTam[fi.Size()]=append(porTam[fi.Size()],h);return nil})
if err!=nil{return inf,err}
for _,g:=range porTam{if len(g)<2{continue};porHash:=map[string][]Hallazgo{};for _,h:=range g{sum,er:=hash(h.Ruta);if er==nil{porHash[sum]=append(porHash[sum],h)}}
for _,d:=range porHash{if len(d)>1{inf.Duplicados=append(inf.Duplicados,d);for _,h:=range d[1:]{inf.Liberable+=h.Bytes}}}}
sort.Slice(inf.Gigantes,func(i,j int)bool{return inf.Gigantes[i].Bytes>inf.Gigantes[j].Bytes});return inf,nil}
func hash(p string)(string,error){f,e:=os.Open(p);if e!=nil{return"",e};defer f.Close();h:=sha256.New();_,e=io.Copy(h,f);return hex.EncodeToString(h.Sum(nil)),e}
func (i Informe)Resumen()string{return fmt.Sprintf("Auditoría solo lectura: %d gigantes, %d grupos duplicados, %d descargas viejas, %d caché. Liberable propuesto %.1f GB. Nada se borra sin tu confirmación ligada a la lista.",len(i.Gigantes),len(i.Duplicados),len(i.Viejas),len(i.Cache),float64(i.Liberable)/1e9)}
