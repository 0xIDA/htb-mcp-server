package tools

import "testing"

func TestPositiveIntArg(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]interface{}
		want    int
		wantErr bool
	}{
		{"default", nil, 20, false},
		{"valid", map[string]interface{}{"per_page": float64(5)}, 5, false},
		{"zero", map[string]interface{}{"per_page": float64(0)}, 0, true},
		{"fraction", map[string]interface{}{"per_page": 1.5}, 0, true},
		{"too large", map[string]interface{}{"per_page": float64(101)}, 0, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := positiveIntArg(test.args, "per_page", 20, 100)
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %t", err, test.wantErr)
			}
			if !test.wantErr && got != test.want {
				t.Fatalf("value = %d, want %d", got, test.want)
			}
		})
	}
}
