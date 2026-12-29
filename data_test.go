package farlook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDataCatalogAndCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("missing workspace credentials")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/data/methods":
			if r.URL.Query().Get("category") != "demo" || r.URL.Query().Get("q") != "a&b" {
				t.Error(r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"id":"store.item"}]}`))
		case "POST /v1/data/store/item":
			var params map[string]any
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil || params["sku"] != "001" || params["cursor"] != "a+b=" {
				t.Error("bad Data input", params, err)
			}
			if r.Header.Get("Idempotency-Key") != "demo" {
				t.Error("missing retry key")
			}
			w.Write([]byte(`{"data":{"sku":"001"},"usage":{"credits":2}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	cfg := NewConfiguration()
	cfg.Servers[0].URL = server.URL
	api := NewAPIClient(cfg).FarlookAPI
	ctx := context.WithValue(context.Background(), ContextAccessToken, "fixture")
	if _, resp, err := api.DataCall(ctx, "..", "search").RequestBody(map[string]any{}).Execute(); err == nil || resp != nil {
		t.Fatal("invalid path must be rejected before HTTP")
	}
	list, _, err := api.DataMethods(ctx).Category("demo").Q("a&b").Execute()
	if err != nil || list["data"].([]any)[0].(map[string]any)["id"] != "store.item" {
		t.Fatal(list, err)
	}
	input := map[string]any{"sku": "001", "cursor": "a+b="}
	page, _, err := api.DataCall(ctx, "store", "item").RequestBody(input).IdempotencyKey("demo").Execute()
	if err != nil || page["data"].(map[string]any)["sku"] != "001" {
		t.Fatal(page, err)
	}
}
