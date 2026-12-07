resource "nix_synced_store_path" "test" {
  installable = {
    flake_output = "nixpkgs#hello"
  }

  from_store = {
    url = "file:///tmp/nix-provider-test-source-store"
  }

  to_store = {
    url = "file:///tmp/nix-provider-test-store"
  }
}
