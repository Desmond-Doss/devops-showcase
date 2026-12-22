output "urls" {
  description = "Local addresses, available once Argo CD has synced."
  value = {
    for app in ["shortlink", "argocd", "grafana"] : app => "http://${app}.localhost:${var.http_port}"
  }
}

output "kube_context" {
  description = "kubectl context of the cluster."
  value       = "kind-${kind_cluster.this.name}"
}
