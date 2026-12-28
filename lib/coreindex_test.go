package elastigo

import "testing"

func TestIndexTypeWithSlash(t *testing.T) {
	for _, tt := range []struct {
		id, want string
	}{
		{"", "/index-xxx/type.has%2Fslash?refresh=true"},
		{"doc", "/index-xxx/type.has%2Fslash/doc?refresh=true"},
	} {
		got, err := GetIndexUrl("index-xxx", "type.has/slash", tt.id, "", 0, "", "", "", 0, "", "", true)
		if err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("id %q: got %q, want %q", tt.id, got, tt.want)
		}
	}
}
