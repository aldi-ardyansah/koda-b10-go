package namesearching

import (
	"reflect"
	"testing"
)

func TestSearchPerson(t *testing.T) {
	users := []string{"John Doe", "Jane Smith", "Jonathan Davis", "Aldi"}

	tests := []struct {
		name    string
		keyword string
		want    []string
	}{
		{name: "partial case-insensitive match", keyword: "jo", want: []string{"John Doe", "Jonathan Davis"}},
		{name: "no match", keyword: "nobody", want: []string{}},
		{name: "empty keyword", keyword: "   ", want: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SearchPerson(users, tt.keyword)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("SearchPerson() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
