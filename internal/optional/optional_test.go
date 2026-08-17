package optional

import "testing"

func TestGetUnset(t *testing.T) {
	var o T[string]
	v, ok := o.Get()
	if ok {
		t.Fatalf("ok=true val=%q", v)
	}
	if v != "" {
		t.Fatalf("zero=%q", v)
	}
}

func TestGetSet(t *testing.T) {
	o := Of("hi")
	v, ok := o.Get()
	if !ok || v != "hi" {
		t.Fatalf("%v %v", v, ok)
	}
}
