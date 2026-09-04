resource "nix_local_store_path" "toplevel" {
  installable = {
    flake_output = "${path.module}#nixosConfigurations.awesomeHost.config.system.build.toplevel"
  }
}

# Re-evaluate the installable on every plan and replace the resource if an upstream input
# (e.g. a flake input) changes the resulting derivation.
resource "nix_local_store_path" "hello" {
  installable = {
    flake_output = "nixpkgs#hello"
  }
  recompute_installable_after_creation = true
}

output "hello_out" {
  value = nix_local_store_path.hello.store_paths["out"]
}
