variable "project_id" {
  type = string
  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{4,28}[a-z0-9]$", var.project_id))
    error_message = "project_id must be a lowercase DNS-safe ID with 6-30 characters."
  }
}
variable "parent" {
  type = string
  validation {
    condition     = var.parent == "none" || can(regex("^(organizations|folders)/[1-9][0-9]*$", var.parent))
    error_message = "An approved parent or explicit parentless sentinel none is required."
  }
}
variable "billing_account" {
  type = string
  validation {
    condition     = can(regex("^billingAccounts/[A-F0-9]{6}-[A-F0-9]{6}-[A-F0-9]{6}$", var.billing_account))
    error_message = "An approved billingAccounts resource is required."
  }
}
variable "owner" {
  type = string
  validation {
    condition     = length(trimspace(var.owner)) > 0
    error_message = "owner is required."
  }
}
variable "approval_reference" {
  type = string
  validation {
    condition     = length(trimspace(var.approval_reference)) > 0
    error_message = "approval_reference is required."
  }
}
variable "live_enabled" {
  type    = string
  default = "false"
  validation {
    condition     = contains(["false", "true"], var.live_enabled)
    error_message = "live_enabled must be false or true."
  }
}
variable "credentials" {
  type      = string
  sensitive = true
}
variable "project" { type = string }
variable "labels" { type = map(string) }
