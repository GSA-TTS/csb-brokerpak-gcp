mock_provider "google" {}

variables {
  project_id         = "sandbox-project"
  parent             = "none"
  billing_account    = "billingAccounts/ABCDEF-123456-ABCDEF"
  owner              = "team:test"
  approval_reference = "approval:test"
  credentials        = "{}"
  project            = "test"
  labels             = {}
}

run "disabled_by_default" {
  command         = plan
  expect_failures = [google_project.project]
}

run "enabled_parentless_plan" {
  command = plan
  variables { live_enabled = "true" }
  assert {
    condition     = google_project.project.org_id == null && google_project.project.folder_id == null
    error_message = "Parentless placement must omit API parent IDs."
  }
  assert {
    condition     = google_project.project.deletion_policy == "PREVENT"
    error_message = "Project deletion must remain protected."
  }
}
