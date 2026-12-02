package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestProviderSchemasAreValid(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	var pResp provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &pResp)
	if pResp.Diagnostics.HasError() {
		t.Fatalf("provider schema diagnostics: %v", pResp.Diagnostics)
	}

	resources := p.Resources(ctx)
	if len(resources) != 6 {
		t.Fatalf("expected 6 resources, got %d", len(resources))
	}
	for _, ctor := range resources {
		r := ctor()
		var sResp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &sResp)
		if sResp.Diagnostics.HasError() {
			t.Fatalf("resource %T schema diagnostics: %v", r, sResp.Diagnostics)
		}
	}

	sources := p.DataSources(ctx)
	if len(sources) != 1 {
		t.Fatalf("expected 1 data source, got %d", len(sources))
	}
	for _, ctor := range sources {
		d := ctor()
		var sResp datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &sResp)
		if sResp.Diagnostics.HasError() {
			t.Fatalf("data source %T schema diagnostics: %v", d, sResp.Diagnostics)
		}
	}
}
