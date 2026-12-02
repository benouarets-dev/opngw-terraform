# Terraform & OpenTofu Provider for opngw

Manage `opngw` pools, APIs, routes (with tiered caching), custom firewall rules, self-hosted
developer portals, signed deployments, and usage metering declaratively via OpenTofu or Terraform
(Protocol v6).

## Build & Local Install

```bash
cd terraform-provider-opngw
go build -o terraform-provider-opngw .
```

Use a dev override in `~/.terraformrc` / `~/.tofurc`:

```hcl
provider_installation {
  dev_overrides {
    "registry.opentofu.org/benouarets-dev/opngw" = "/absolute/path/to/terraform-provider-opngw"
  }
  direct {}
}
```

## Authentication

Set `OPNGW_ENDPOINT`, `OPNGW_TOKEN` (scoped API token from `POST /api/me/tokens?api-version=1`), and
`OPNGW_TENANT_ID`, or pass them directly in the `provider "opngw"` block.

## Resources & Data Sources

- `opngw_pool` — upstream target pool (`targets`, `tls`, `protocol`, `slow_start_ms`)
- `opngw_api` — API grouping routes
- `opngw_route` — host/prefix route with access rules and tiered caching (`cache_enabled`, `cache_default_ttl_seconds`, `cache_tiered`)
- `opngw_firewall_rule` — custom WAF expression rule
- `opngw_portal` — self-hosted developer portal & scoped self-service API keys
- `opngw_deployment` — publishes the tenant's draft as a signed snapshot when `triggers` change
- `data.opngw_usage` — reads tenant metering totals (`total_requests`, `since`)

## Development

```sh
scripts/check.sh   # gofmt, go vet, tests, secret scan
```

Part of [opngw](https://github.com/benouarets-dev/opngw); the provider talks to its management API
(`/api/…?api-version=1`).

## License

[AGPL-3.0-only](LICENSE)
