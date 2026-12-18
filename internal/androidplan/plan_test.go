package androidplan
import("strings";"testing")
func TestPlan(t *testing.T){s:=Diagnosticar(Estado{128,101.3,6});if !strings.Contains(s,"20.7")||len(Plan())!=6{t.Fatal(s)}}
