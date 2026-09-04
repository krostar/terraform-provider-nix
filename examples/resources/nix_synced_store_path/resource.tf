resource "nix_local_store_path" "toplevel" {
  installable = {
    flake_output = "${path.module}#nixosConfigurations.awesomeHost.config.system.build.toplevel"
  }
}

# Copy the closure to a remote store over SSH.
resource "nix_synced_store_path" "remote" {
  installable = {
    store_path = nix_local_store_path.toplevel.store_paths["out"]
  }
  to_store = {
    hostname = "some-remote-host"
    user     = "deploy"
    key_path = "/run/secrets/deploy_ssh_key"
    compress = true
  }
  check_signatures = false
}

# Or copy to any store by raw URL (file://, s3://, ...).
resource "nix_synced_store_path" "cache" {
  installable = {
    store_path = nix_local_store_path.toplevel.store_paths["out"]
  }
  to_store = {
    url = "file:///var/cache/nix"
  }
}
