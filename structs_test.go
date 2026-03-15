// structs_test.go
package nws

import "testing"

func TestCelsiusToFahrenheit_Nil(t *testing.T) {
	_, ok := CelsiusToFahrenheit(UnitValue{Value: nil})
	if ok {
		t.Error("expected ok=false for nil UnitValue")
	}
}

func TestCelsiusToFahrenheit_Value(t *testing.T) {
	v := 0.0
	f, ok := CelsiusToFahrenheit(UnitValue{Value: &v})
	if !ok {
		t.Error("expected ok=true")
	}
	if f != 32.0 {
		t.Errorf("expected 32.0, got %f", f)
	}
}
