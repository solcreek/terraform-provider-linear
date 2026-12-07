terraform {
  required_version = ">= 1.6.0"

  required_providers {
    linear = {
      source  = "solcreek/linear"
      version = "~> 0.2.0"
    }
  }

  # Optional (OpenTofu 1.7+): encrypt state at rest with PBKDF2 + AES-GCM
  # encryption {
  #   key_provider "pbkdf2" "state" {
  #     passphrase = var.state_passphrase
  #   }
  #   method "aes_gcm" "state" {
  #     keys = key_provider.pbkdf2.state
  #   }
  #   state {
  #     method   = method.aes_gcm.state
  #     enforced = true
  #   }
  # }
}

# Reads LINEAR_API_KEY from environment by default
provider "linear" {}
