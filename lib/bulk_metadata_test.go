package elastigo

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestWriteBulkBytesEscapesMetadata(t *testing.T) {
	date := time.Unix(1, 0)
	data, err := WriteBulkBytes("update", "in\"dex", "ty\\pe", "id\n2", "p\tr", "1\rs", &date, "{}")
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(data, []byte("\n"))
	if len(lines) != 3 || string(lines[1]) != "{}" || len(lines[2]) != 0 {
		t.Fatalf("unexpected bulk lines: %q", data)
	}
	var action map[string]map[string]interface{}
	if err := json.Unmarshal(lines[0], &action); err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"_index": "in\"dex", "_type": "ty\\pe", "_id": "id\n2", "_parent": "p\tr",
		"_retry_on_conflict": float64(3), "ttl": "1\rs", "_timestamp": "1000",
	}
	if !reflect.DeepEqual(action["update"], want) {
		t.Fatalf("got %#v, want %#v", action["update"], want)
	}
}

func TestWriteBulkBytesOmitsUnsetMetadata(t *testing.T) {
	data, err := WriteBulkBytes("index", "books", "title", "", "", "", nil, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\"index\":{\"_index\":\"books\",\"_type\":\"title\"}}\n{}\n"
	if string(data) != want {
		t.Fatalf("got %q, want %q", data, want)
	}
}
