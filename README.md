# Terraform Provider for 1Password

## Installation

Build the provider: `go build -o terraform-provider-onepassword`.

Place binary in `~/.terraform.d/plugins/registry.terraform.io/andreimerlescu/onepassword/1.0.0/<os>_<arch>/`.

Run `terraform init`.

## Configuration

In your Terraform file (.tf or .hcl):

```hcl
terraform {
  required_providers {
    onepassword = {
      source = "andreimerlescu/terraform-provider-onepassword"
      version = "1.0.0"
    }
  }
}

variable "OP_SERVICE_ACCOUNT_TOKEN" {
  default = ""
  type = string
}

provider "onepassword" {
  # token = "your_token"  # Optional; defaults to env var
  token = var.OP_SERVICE_ACCOUNT_TOKEN
}
```

Export the service account token:

```bash
export OP_SERVICE_ACCOUNT_TOKEN=<your-service-account-token>
```

## Usage

Use the data source to resolve `op://` references:

```hcl
data "onepassword_secret" "example" {
  reference = "op://vault/item/field"
}

resource "example_resource" "example" {
  sensitive_value = data.onepassword_secret.example.value
}
```

During `terraform plan`, the provider uses the 1Password SDK to resolve `op://` prefixed strings 
in the data source, fetching the secret value via the configured token. The value is computed 
and shown as sensitive in the plan output.
