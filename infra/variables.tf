variable "cluster_name" {
  description = "Name of the local kind cluster."
  type        = string
  default     = "devops-showcase"
}

variable "repo_url" {
  description = "Git repository Argo CD deploys from. Point it at your fork."
  type        = string
  default     = "https://github.com/Desmond-Doss/devops-showcase.git"
}

variable "revision" {
  description = "Branch, tag or commit Argo CD tracks."
  type        = string
  default     = "main"
}

variable "http_port" {
  description = "Port on 127.0.0.1 where the gateway listens."
  type        = number
  default     = 8080
}
