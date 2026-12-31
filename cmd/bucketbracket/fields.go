package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// encoding/json matches struct fields without regard to case and accepts
// repeated names. Check the original keys before that information is lost.
// The keys inside a metric map are user labels and remain case sensitive.
var fields = map[string][]string{
	"snapshot": {"id", "bounds", "cumulative", "count", "sum_text"},
	"matrix":   {"status", "warnings", "infos", "data"},
	"data":     {"resultType", "result"},
	"result":   {"metric", "values", "histograms"},
}

func decodeInput(raw []byte, kind string, dst any) error {
	if !utf8.Valid(raw) {
		return errors.New("expected UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := checkKeys(d, kind, 0); err != nil {
		return err
	}
	return json.Unmarshal(raw, dst)
}

func checkKeys(d *json.Decoder, kind string, depth int) error {
	if depth > 32 {
		return errors.New("JSON nesting exceeds 32")
	}
	token, err := d.Token()
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)
		for d.More() {
			t, err := d.Token()
			if err != nil {
				return err
			}
			key, ok := t.(string)
			if !ok || seen[key] {
				return fmt.Errorf("invalid or repeated key %q", key)
			}
			seen[key] = true
			if kind == "metric" {
				label, e := d.Token()
				if e != nil {
					return e
				}
				if _, ok := label.(string); !ok {
					return errors.New("expected a string label")
				}
				continue
			}
			child := ""
			for _, name := range fields[kind] {
				if strings.EqualFold(key, name) {
					if name != key {
						return fmt.Errorf("use the exact field name %q", name)
					}
					child = name
					break
				}
			}
			if err := checkKeys(d, child, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for d.More() {
			if err := checkKeys(d, kind, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = d.Token()
	return err
}
