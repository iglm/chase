package androidaudit
import("os";"path/filepath";"testing";"time")
func TestAuditar(t *testing.T){d:=t.TempDir();os.MkdirAll(filepath.Join(d,"Download"),0755);p:=filepath.Join(d,"Download","viejo.bin");os.WriteFile(p,[]byte("hola"),0644);os.Chtimes(p,time.Now().Add(-100*24*time.Hour),time.Now().Add(-100*24*time.Hour));os.WriteFile(filepath.Join(d,"a.txt"),[]byte("igual"),0644);os.WriteFile(filepath.Join(d,"b.txt"),[]byte("igual"),0644);inf,e:=Auditar(d,time.Now());if e!=nil||len(inf.Viejas)!=1||len(inf.Duplicados)!=1{t.Fatalf("%+v %v",inf,e)}}
