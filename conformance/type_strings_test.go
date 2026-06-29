// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package conformance

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	iceberg "github.com/apache/iceberg-go"
)

func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)

	return filepath.Join(filepath.Dir(file), "..", "iceberg-testing", "table-spec")
}

func loadJSONL(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var cases []map[string]any
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var c map[string]any
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		cases = append(cases, c)
	}

	return cases
}

// parseType parses a schema-JSON type string the way it appears on a field.
func parseType(typeStr string) (iceberg.Type, error) {
	quoted, _ := json.Marshal(typeStr)
	body := fmt.Appendf(nil, `{"id":1,"name":"x","required":false,"type":%s}`, quoted)
	var f iceberg.NestedField
	if err := json.Unmarshal(body, &f); err != nil {
		return nil, err
	}

	return f.Type, nil
}

// TestTypeStrings asserts each type-string case parses to the expected fields and
// re-serializes to the canonical form (and that reject cases are rejected). Each case
// is a subtest, so a divergence shows up by id.
func TestTypeStrings(t *testing.T) {
	dir := fixturesDir()
	if _, err := os.Stat(dir); err != nil {
		t.Skip("iceberg-testing submodule not initialized (git submodule update --init)")
	}
	for _, kind := range []string{"decimal", "fixed", "geometry"} {
		for _, c := range loadJSONL(t, filepath.Join(dir, "types", kind, "cases.jsonl")) {
			t.Run(c["id"].(string), func(t *testing.T) {
				checkTypeString(t, c)
			})
		}
	}
}

func checkTypeString(t *testing.T, c map[string]any) {
	input := c["input"].(string)
	typ, err := parseType(input)
	if !c["accept"].(bool) {
		if err == nil {
			t.Fatalf("expected reject, parsed %q to %s", input, typ)
		}

		return
	}
	if err != nil {
		t.Fatalf("expected to parse %q, got error: %v", input, err)
	}
	if got, want := typ.String(), c["canonical"].(string); got != want {
		t.Errorf("re-serialized %q, want canonical %q", got, want)
	}
	parsed, ok := c["parsed"].(map[string]any)
	if !ok {
		return
	}
	switch ft := typ.(type) {
	case iceberg.FixedType:
		if got, want := ft.Len(), int(parsed["length"].(float64)); got != want {
			t.Errorf("length %d, want %d", got, want)
		}
	case iceberg.DecimalType:
		if got, want := ft.Precision(), int(parsed["precision"].(float64)); got != want {
			t.Errorf("precision %d, want %d", got, want)
		}
		if got, want := ft.Scale(), int(parsed["scale"].(float64)); got != want {
			t.Errorf("scale %d, want %d", got, want)
		}
	}
}
