// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestCheckProductFailureRecordsFeatureFlagOnSpan(t *testing.T) {
	provider := memprovider.NewInMemoryProvider(map[string]memprovider.InMemoryFlag{
		"productCatalogFailure": {
			Key:            "productCatalogFailure",
			State:          memprovider.Enabled,
			DefaultVariant: "on",
			Variants:       map[string]any{"on": true, "off": false},
		},
	})
	if err := openfeature.SetProviderAndWait(provider); err != nil {
		t.Fatalf("set provider: %v", err)
	}
	t.Cleanup(openfeature.Shutdown)

	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, span := tp.Tracer("test").Start(context.Background(), "GetProduct")

	p := &productCatalog{}
	if !p.checkProductFailure(ctx, "OLJCESPC7Z") {
		t.Fatal("expected productCatalogFailure to evaluate to true")
	}
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("expected 1 span, got %d", len(spans))
	}
	got := map[attribute.Key]attribute.Value{}
	for _, kv := range spans[0].Attributes() {
		got[kv.Key] = kv.Value
	}

	want := map[attribute.Key]attribute.Value{
		"feature_flag.key":            attribute.StringValue("productCatalogFailure"),
		"feature_flag.provider.name":  attribute.StringValue("InMemoryProvider"),
		"feature_flag.result.value":   attribute.BoolValue(true),
		"feature_flag.result.variant": attribute.StringValue("on"),
		"feature_flag.result.reason":  attribute.StringValue("static"),
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("attribute %s = %v, want %v", k, got[k].Emit(), v.Emit())
		}
	}
}
