package modules

import "testing"

func TestCapabilitiesOf(t *testing.T) {
	cases := []struct {
		source string
		want   SourceCaps
	}{
		{SourcePostgres, SourceCaps{ColumnDrivenForms: true}},
		{"dynamodb", SourceCaps{}},
		{"", SourceCaps{}},
		{"otro", SourceCaps{}},
	}
	for _, tc := range cases {
		if got := CapabilitiesOf(tc.source); got != tc.want {
			t.Errorf("CapabilitiesOf(%q) = %+v, quería %+v", tc.source, got, tc.want)
		}
	}
}
