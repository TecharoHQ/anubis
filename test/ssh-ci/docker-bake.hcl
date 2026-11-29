variable "ALPINE_VERSION" { default = "3.24" }
variable "GO_VERSION" { default = "" }

group "default" {
  targets = [
    "ci-runner",
  ]
}

target "ci-runner" {
  args = {
    ALPINE_VERSION = "3.24"
    GO_VERSION = GO_VERSION
  }
  context = "."
  dockerfile = "./Dockerfile"
  platforms = [
    "linux/amd64",
    "linux/arm64",
    "linux/ppc64le",
    "linux/riscv64",
  ]
  pull = true
  tags = [
    "ghcr.io/techarohq/anubis/ci-runner:latest"
  ]
}
