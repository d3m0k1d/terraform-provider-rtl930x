package provider

import (
	"testing"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
)

func TestExclusionsOverlap(t *testing.T) {
	for _, tt := range []struct {
		name string
		a, b client.DHCPExclusion
		want bool
	}{
		{
			name: "intersecting ranges",
			a:    client.DHCPExclusion{Start: "192.0.2.10", End: "192.0.2.20"},
			b:    client.DHCPExclusion{Start: "192.0.2.20", End: "192.0.2.30"},
			want: true,
		},
		{
			name: "disjoint ranges",
			a:    client.DHCPExclusion{Start: "192.0.2.10", End: "192.0.2.20"},
			b:    client.DHCPExclusion{Start: "192.0.2.21", End: "192.0.2.30"},
		},
		{
			name: "single address inside range",
			a:    client.DHCPExclusion{Start: "192.0.2.15"},
			b:    client.DHCPExclusion{Start: "192.0.2.10", End: "192.0.2.20"},
			want: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := exclusionsOverlap(tt.a, tt.b); got != tt.want {
				t.Fatalf("exclusionsOverlap() = %v; want %v", got, tt.want)
			}
		})
	}
}
