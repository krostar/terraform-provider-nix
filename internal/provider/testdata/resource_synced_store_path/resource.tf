resource "nix_synced_store_path" "test" {
  installable = {
    store_path = "/nix/store/00000000000000000000000000000000-hello"
  }

  to_store = {
    url = "file:///tmp/nix-provider-test-store"
  }
}
