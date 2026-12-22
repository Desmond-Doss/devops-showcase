# Decisions

| Area | Choice | Why | Considered |
|---|---|---|---|
| Cluster | kind | Real Kubernetes in one container, recreated in a minute | k3d, minikube |
| Infrastructure | OpenTofu | Open licence, Terraform language | Terraform |
| Delivery | Argo CD, app of apps | Git is the only way in; drift is corrected automatically | Flux |
| Routing | Gateway API with Envoy Gateway | Successor of Ingress; ingress-nginx was retired in March 2026 | Traefik, Cilium |
| Database | CloudNativePG | Failover and credentials handled by an operator | A plain StatefulSet |
| Metrics and logs | Prometheus, Loki, Grafana, Alloy | Alloy replaces Promtail, which is end of life | OpenTelemetry Collector |
| Policies | Kyverno, Pod Security Standards | Verifies signatures natively; policies are YAML | OPA Gatekeeper |
| Signing | Cosign, keyless | There is no private key to store or leak | A key pair |
| Secrets | SOPS with age | Encrypted values are reviewed and versioned with the code | External Secrets |

## Boundaries

- **OpenTofu stops at Argo CD.** It creates only what GitOps needs to start.
  Two tools managing the same resources would undo each other's work.
- **CI does not know the cluster.** It writes a digest to git. A leaked CI token
  cannot reach the cluster directly.
- **Everything is pinned.** Actions by commit, images by digest, charts by
  version. Tags can be moved: in March 2026 most tags of `trivy-action` were
  pointed at malware. Renovate proposes updates after a week.
- **Liveness ignores the database.** Restarting the application cannot repair
  PostgreSQL. Readiness checks it and takes the replica out of rotation.

## Before using this in production

This setup is sized for a laptop. The following is missing on purpose:

- TLS on the gateway, for example with cert-manager
- Single sign-on for Argo CD and Grafana
- Several nodes, three database instances and database backups
- Object storage for Loki and long-term storage for metrics
- Alertmanager with a real receiver
- Remote, encrypted OpenTofu state
- Branch protection. CI commits digests to `main`, so protected branches need a
  separate deployment repository or an app allowed to bypass the rule
