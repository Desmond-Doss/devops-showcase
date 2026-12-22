# DevOps Showcase

[![ci](https://github.com/Desmond-Doss/devops-showcase/actions/workflows/ci.yml/badge.svg)](https://github.com/Desmond-Doss/devops-showcase/actions/workflows/ci.yml)

A complete delivery platform that runs on one laptop. A small link shortener is
the passenger; the point is the road it travels from `git push` to a monitored
deployment.

```mermaid
flowchart LR
  dev([git push]) --> ci
  subgraph gh [GitHub]
    ci[Test, build,<br/>scan, sign] --> reg[(GHCR)]
    ci -->|new digest| repo[(Git repository)]
  end
  subgraph k8s [kind cluster]
    argo[Argo CD] --> kyverno{Kyverno:<br/>signed by CI?}
    kyverno -->|yes| app[shortlink]
    app --> db[(PostgreSQL)]
    gw[Envoy Gateway] --> app
    app -.->|metrics, logs| obs[Prometheus, Loki,<br/>Grafana]
  end
  argo -->|pulls| repo
  app -->|image| reg
  user([Browser]) --> gw
```

![The link shortener after a load test](docs/images/shortlink.png)

## Quick start

You need Docker with about 6 GB of free memory, plus
[Task](https://taskfile.dev), [OpenTofu](https://opentofu.org), kubectl and
[SOPS](https://getsops.io). `task test` also uses Go, Node.js, Helm and Trivy;
`task load` uses k6.

`secrets/grafana.enc.yaml` can be decrypted only by its owner, so
[replace it with your own](#use-it-as-a-template) first. Then:

```sh
task up      # cluster and Argo CD; Argo CD deploys the rest
task status  # wait until everything is Synced and Healthy
```

| Address | What | Sign in |
|---|---|---|
| http://shortlink.localhost:8080 | The application | none |
| http://argocd.localhost:8080 | Deployments | `admin`, `task password:argocd` |
| http://grafana.localhost:8080 | Dashboards and logs | `admin`, `task password:grafana` |

`task load` sends traffic worth looking at in Grafana. `task stop` and `task start`
pause and resume the cluster with its data; `task down` deletes everything. Run
`task` for the full list.

## How a change reaches the cluster

1. A pull request runs tests against a real PostgreSQL, linters, a
   configuration scan and an image scan.
2. On `main`, CI pushes the image with an SBOM and provenance, signs it with its
   own workflow identity, and commits the image digest to
   `deploy/shortlink/values.yaml`.
3. Argo CD notices the commit and applies it. CI has no access to the cluster.
4. Kyverno verifies the signature and rejects any image that this workflow did
   not build.

To roll back, revert the digest commit.

## Layout

| Path | Contents |
|---|---|
| `app/` | Go API, React interface, one Dockerfile |
| `infra/` | OpenTofu: the cluster, Argo CD and one secret |
| `deploy/apps/` | The list of everything Argo CD deploys, with versions |
| `deploy/platform/` | Gateway, policies and values for upstream charts |
| `deploy/shortlink/` | Helm chart of the application, its alerts and dashboard |
| `secrets/` | Values encrypted with SOPS |
| `tests/load/` | k6 load test |

[docs/decisions.md](docs/decisions.md) explains why each tool was chosen and what
to change for production.

## Use it as a template

1. Fork the repository and replace `Desmond-Doss` and `desmond-doss` with your
   account everywhere except in the Go import paths, where it is only a name.
2. Create a key with `age-keygen` in the location
   [SOPS expects](https://getsops.io/docs/#encrypting-using-age), and put the
   public key in `.sops.yaml`.
3. Write `admin-user` and `admin-password` to `secrets/grafana.enc.yaml`, then
   run `sops encrypt --in-place secrets/grafana.enc.yaml` before committing.
4. Push to `main` and wait for CI to record the first image digest.
