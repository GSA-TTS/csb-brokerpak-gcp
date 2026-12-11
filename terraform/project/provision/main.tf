resource "google_project" "project" {
  name                = var.project_id
  project_id          = var.project_id
  org_id              = startswith(var.parent, "organizations/") ? split("/", var.parent)[1] : null
  folder_id           = startswith(var.parent, "folders/") ? split("/", var.parent)[1] : null
  billing_account     = trimprefix(var.billing_account, "billingAccounts/")
  auto_create_network = false
  deletion_policy     = "PREVENT"
  labels              = merge(var.labels, { managed-by = "cloud-service-broker", environment = "sandbox" })

  lifecycle {
    prevent_destroy = true
    precondition {
      condition     = var.live_enabled == "true"
      error_message = "Project vending is disabled until an operator approves and enables this offering."
    }
  }
}
