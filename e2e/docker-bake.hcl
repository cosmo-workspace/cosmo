# The images of COSMO for the E2E tests, built from the local source (`make images`).
# Run `docker buildx bake -f e2e/docker-bake.hcl` in the root of the repository: the context is the working
# directory, and bake asks for a permission to read a context out of it.
# `make images` builds the binaries first: the contexts "builder" of the targets.
variable "IMAGE_TAG" {
  default = "e2e"
}

group "default" {
  targets = ["controller-manager", "dashboard"]
}

target "controller-manager" {
  context    = "."
  dockerfile = "dockerfile/controller-manager.Dockerfile"
  tags       = ["cosmo-controller-manager:${IMAGE_TAG}"]
  # the binary built by `make images`, in place of the stage "builder"
  contexts = { builder = "e2e/bin/images/controller-manager" }
}

target "dashboard" {
  context    = "."
  dockerfile = "dockerfile/dashboard.Dockerfile"
  tags       = ["cosmo-dashboard:${IMAGE_TAG}"]
  # the binary built by `make images`, in place of the stage "builder"
  contexts = { builder = "e2e/bin/images/dashboard" }
}
