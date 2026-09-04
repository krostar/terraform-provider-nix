resource "nix_local_store_path" "test" {
  installable = {
    flake_output = "nixpkgs#hello"
    expression   = "1 + 1"
  }
}
