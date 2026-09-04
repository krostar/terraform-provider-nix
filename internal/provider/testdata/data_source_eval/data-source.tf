data "nix_eval" "test" {
  installable = {
    expression = "1 + 1"
  }
}
