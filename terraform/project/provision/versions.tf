terraform {
  required_version = ">= 1.11.8"
  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "7.36.0"
    }
  }
}
