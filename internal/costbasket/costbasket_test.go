package costbasket

import "testing"

func TestCostPerSuccessIncludesFailures(t *testing.T) {
	r := Measure([]Result{{"a", true, 100, 10}, {"b", false, 300, 20}, {"c", true, 100, 30}})
	if r.CostPerSuccess != 250 || r.Successes != 2 {
		t.Fatalf("%+v", r)
	}
	if len(Basket) != 8 {
		t.Fatal("canasta")
	}
}
