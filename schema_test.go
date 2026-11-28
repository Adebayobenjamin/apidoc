package apidoc

import (
	"encoding/json"
	"reflect"
	"testing"
)

type rawMessageDTO struct {
	Settings json.RawMessage  `json:"settings" description:"Any JSON value" example:"{\"mode\":\"auto\"}"`
	Extra    *json.RawMessage `json:"extra"`
}

func TestRawMessageIsAnyJSONValueNotAnArrayOfBytes(t *testing.T) {
	schema := newSchemaCollector().structToSchema(reflect.TypeOf(rawMessageDTO{}))
	props := schema["properties"].(map[string]any)

	settings := props["settings"].(map[string]any)
	if _, isArray := settings["type"]; isArray {
		t.Fatalf("json.RawMessage got a type, want any JSON value: %v", settings)
	}
	if settings["description"] != "Any JSON value" {
		t.Fatalf("description tag dropped: %v", settings)
	}
	if ex, ok := settings["example"].(map[string]any); !ok || ex["mode"] != "auto" {
		t.Fatalf("example tag not parsed as JSON: %#v", settings["example"])
	}

	extra := props["extra"].(map[string]any)
	if extra["nullable"] != true || extra["type"] != nil {
		t.Fatalf("*json.RawMessage want nullable any value: %v", extra)
	}
}

func TestRawMessageExampleThatIsNotJSONStaysText(t *testing.T) {
	if got := convertExample("not json", reflect.TypeOf(json.RawMessage{})); got != "not json" {
		t.Fatalf("an example that isn't JSON must be shown as written, got %#v", got)
	}
}
