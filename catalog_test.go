package kwaishop_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	kwaishop "github.com/whalesky-labs/kwaishop-sdk-golang"
	"github.com/whalesky-labs/kwaishop-sdk-golang/message"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}
}

// Exercise every public service method through the real HTTP request builder.
func TestCatalog(t *testing.T) {
	var catalog []struct {
		Method, Verb, Package string
		Input                 []struct {
			Name, Type string
			Required   bool
		}
	}
	readCatalog(t, "resources/api.json", &catalog)
	var examples map[string]string
	if path := os.Getenv("KWAISHOP_EXAMPLES"); path != "" {
		readCatalog(t, path, &examples)
	}
	byName := map[string]int{}
	for i, op := range catalog {
		byName[op.Method] = i
	}
	if len(catalog) != 352 || len(byName) != len(catalog) {
		t.Fatal("missing or duplicate methods")
	}
	var currentPackage string
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			if err := r.ParseMultipartForm(1024); err != nil {
				t.Fatal(err)
			}
		} else if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		name := r.Form.Get("method")
		index, ok := byName[name]
		if !ok {
			t.Fatalf("unexpected or duplicate method %q", name)
		}
		delete(byName, name)
		op := catalog[index]
		if op.Package != currentPackage || op.Verb != r.Method || r.URL.Path != "/"+strings.ReplaceAll(name, ".", "/") {
			t.Fatalf("wrong routing for %s: %s %s", name, r.Method, r.URL.Path)
		}
		var params map[string]json.RawMessage
		if err := json.Unmarshal([]byte(r.Form.Get("param")), &params); err != nil || params == nil {
			t.Fatalf("%s invalid param: %v", name, err)
		}
		for _, field := range op.Input {
			_, present := params[field.Name]
			if field.Type == "Bytes" {
				if present || r.MultipartForm == nil || len(r.MultipartForm.File[field.Name]) != 1 {
					t.Fatalf("%s invalid upload: %s", name, field.Name)
				}
			} else if field.Required != present {
				t.Fatalf("%s invalid presence: %s", name, field.Name)
			}
		}
		if body, ok := examples[name]; ok {
			delete(examples, name)
			return response(200, body), nil
		}
		return response(200, `{"result":1}`), nil
	})
	c := kwaishop.NewClient("app", "secret", "sign", kwaishop.WithHTTPClient(&http.Client{Transport: transport}))
	client := reflect.ValueOf(c).Elem()
	for i := 0; i < client.NumField(); i++ {
		field := client.Type().Field(i)
		if !field.IsExported() || field.Name == "Auth" {
			continue
		}
		svc := client.Field(i)
		currentPackage = strings.ToLower(field.Name)
		for j := 0; j < svc.NumMethod(); j++ {
			method := svc.Method(j)
			params := reflect.New(method.Type().In(2).Elem())
			for f := 0; f < params.Elem().NumField(); f++ {
				value := params.Elem().Field(f)
				if value.Type() == reflect.TypeFor[*kwaishop.File]() {
					value.Set(reflect.ValueOf(&kwaishop.File{Name: "file.bin", Content: []byte{0, 255}}))
				}
			}
			out := method.Call([]reflect.Value{reflect.ValueOf(context.Background()), reflect.ValueOf("shop"), params})
			if !out[1].IsNil() {
				t.Fatal(field.Name, svc.Type().Method(j).Name, out[1].Interface())
			}
		}
	}
	if len(byName) > 0 {
		t.Fatal("unexercised methods", byName)
	}
	if len(examples) > 0 {
		t.Fatal("unconsumed examples", len(examples))
	}
}

func readCatalog(t *testing.T, path string, dst any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, dst); err != nil {
		t.Fatal(err)
	}
}

func TestEvents(t *testing.T) {
	var events []struct{ Name string }
	readCatalog(t, "resources/events.json", &events)
	seen := map[string]bool{}
	for _, v := range events {
		payload, err := (message.Event{Event: v.Name, Info: "{}"}).Payload()
		if err != nil || payload == nil || reflect.TypeOf(payload).Kind() != reflect.Pointer || seen[v.Name] {
			t.Fatal(v.Name, err)
		}
		seen[v.Name] = true
	}
	if len(seen) != 64 {
		t.Fatal(len(seen))
	}
}
