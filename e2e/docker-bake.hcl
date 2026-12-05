# The images of COSMO for the E2E tests, built from the local source (`make images`).
# Run `docker buildx bake -f e2e/docker-bake.hcl` in the root of the repository: the context is the working
# directory, and bake asks for a permission to read a context out of it.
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
}

target "dashboard" {
  context    = "."
  dockerfile = "dockerfile/dashboard.Dockerfile"
  tags       = ["cosmo-dashboard:${IMAGE_TAG}"]
}
