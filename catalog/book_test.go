package catalog

import (
	"strings"
	"testing"
)

func TestLoadCSV(t *testing.T) {
	books, err := LoadCSV(strings.NewReader("id,title,loan_days\n0,Zero,0\n7,Seven,30\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Book{{0, "Zero", 0}, {7, "Seven", 30}}
	if len(books) != len(want) || books[0] != want[0] || books[1] != want[1] {
		t.Fatalf("got %v, want %v", books, want)
	}
}

func TestLoadCSVErrors(t *testing.T) {
	const header = "id,title,loan_days\n"
	tests := []struct {
		name, input, line string
	}{
		{"empty input", "", "line 1"},
		{"wrong header", "id,name,loan_days\n", "line 1"},
		{"id not a number", header + "x,A,0\n", "line 2"},
		{"id not whole", header + "1.5,A,0\n", "line 2"},
		{"negative id", header + "-1,A,0\n", "line 2"},
		{"empty title", header + "1,,0\n", "line 2"},
		{"negative loan days", header + "1,A,-3\n", "line 2"},
		{"loan days not a number", header + "1,A,soon\n", "line 2"},
		{"too few fields", header + "1,A\n", "line 2"},
		{"too many fields", header + "1,A,0,extra\n", "line 2"},
		{"bad quote", header + "1,\"A,0\n", "line 2"},
		{"duplicate id", header + "7,A,0\n8,B,0\n7,C,0\n", "line 4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCSV(strings.NewReader(tt.input))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.line) {
				t.Fatalf("error %q does not name %s", err, tt.line)
			}
		})
	}
}
