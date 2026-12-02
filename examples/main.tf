terraform {
  required_providers {
    opngw = {
      source  = "registry.opentofu.org/benouarets-dev/opngw"
      version = ">= 0.0.1"
    }
  }
}

provider "opngw" {
  # Or set OPNGW_ENDPOINT, OPNGW_TOKEN, OPNGW_TENANT_ID
  endpoint  = "https://console.example.com"
  tenant_id = var.tenant_id
}

variable "tenant_id" {
  type = string
}

resource "opngw_pool" "orders" {
  name     = "orders-backend"
  targets  = ["10.0.1.10:8080", "10.0.1.11:8080"]
  protocol = "http1"
}

resource "opngw_api" "orders" {
  name = "orders"
}

resource "opngw_route" "orders" {
  api_id                    = opngw_api.orders.id
  pool_id                   = opngw_pool.orders.id
  host                      = "api.example.com"
  prefix                    = "/orders"
  api_key_scopes            = ["orders:read"]
  cache_enabled             = true
  cache_default_ttl_seconds = 60
  cache_tiered              = true
}

resource "opngw_firewall_rule" "block_admin" {
  position    = 10
  description = "Block external /admin"
  expression  = "http.path starts_with \"/orders/admin\""
  action_type = "block"
}

resource "opngw_portal" "dev" {
  enabled              = true
  title                = "Acme Developer Portal"
  description          = "Self-hosted OpenAPI docs and scoped API keys."
  public_docs          = true
  self_service_keys    = true
  allowed_scopes       = ["orders:read"]
  max_keys_per_user    = 3
  default_key_ttl_days = 30
}

resource "opngw_deployment" "live" {
  triggers = {
    route = opngw_route.orders.id
    rule  = opngw_firewall_rule.block_admin.id
  }
}

data "opngw_usage" "last_30_days" {
  days = 30
}

output "total_requests_30d" {
  value = data.opngw_usage.last_30_days.total_requests
}
