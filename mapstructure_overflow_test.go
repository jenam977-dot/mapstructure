package mapstructure

import (
	"encoding/json"
	"testing"
)

func TestDecodeNumericOverflow(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   map[string]interface{}
		out  interface{}
	}{
		{"int to int8", map[string]interface{}{"V": 300}, &struct{ V int8 }{}},
		{"uint to int8", map[string]interface{}{"V": uint(300)}, &struct{ V int8 }{}},
		{"uint64 to int64", map[string]interface{}{"V": uint64(1) << 63}, &struct{ V int64 }{}},
		{"float to int", map[string]interface{}{"V": 1e30}, &struct{ V int }{}},
		{"json.Number to int8", map[string]interface{}{"V": json.Number("300")}, &struct{ V int8 }{}},
		{"int to uint8", map[string]interface{}{"V": 300}, &struct{ V uint8 }{}},
		{"uint to uint8", map[string]interface{}{"V": uint(300)}, &struct{ V uint8 }{}},
		{"float to uint8", map[string]interface{}{"V": 300.0}, &struct{ V uint8 }{}},
		{"json.Number to uint8", map[string]interface{}{"V": json.Number("300")}, &struct{ V uint8 }{}},
	}
	for _, tc := range cases {
		if err := Decode(tc.in, tc.out); err == nil {
			t.Errorf("%s: expected overflow error, got nil (result %+v)", tc.name, tc.out)
		}
	}

	// In-range values must still decode.
	var ok struct {
		I int8
		U uint8
	}
	if err := Decode(map[string]interface{}{"I": 127, "U": 255.0}, &ok); err != nil {
		t.Fatalf("in-range decode failed: %v", err)
	}
	if ok.I != 127 || ok.U != 255 {
		t.Errorf("in-range decode wrong: %+v", ok)
	}
}
