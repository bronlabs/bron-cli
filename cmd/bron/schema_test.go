package main

import (
	"encoding/json"
	"testing"
)

func TestFirstExampleKeepsNonStringExamples(t *testing.T) {
	cases := []struct{ schema, want string }{
		{`{"examples":["10.5"]}`, "10.5"},
		{`{"examples":[false]}`, "false"},
		{`{"examples":[["a","b"]]}`, `["a","b"]`},
		{`{"examples":[{"a":1}]}`, `{"a":1}`},
		{`{"example":7}`, "7"},
		{`{"examples":[null,""]}`, ""},
		{`{}`, ""},
	}
	for _, c := range cases {
		var pm map[string]interface{}
		if err := json.Unmarshal([]byte(c.schema), &pm); err != nil {
			t.Fatal(err)
		}
		if got := firstExample(pm); got != c.want {
			t.Errorf("%s: got %q, want %q", c.schema, got, c.want)
		}
	}
}
