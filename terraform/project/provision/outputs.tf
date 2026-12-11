output "project_id" { value = google_project.project.project_id }
output "project_number" { value = google_project.project.number }
output "parent" { value = var.parent }
output "owner" { value = var.owner }
output "approval_reference" { value = var.approval_reference }
output "lifecycle_policy" { value = "operator-managed-retention; automatic project deletion disabled" }
