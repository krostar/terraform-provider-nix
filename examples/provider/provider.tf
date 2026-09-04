provider "nix" {
  # Optional: path to the nix binary (defaults to "nix" on PATH).
  nix_bin_path = "/run/current-system/sw/bin/nix"

  # Optional: experimental features enabled in addition to the always-required
  # "nix-command" and "flakes".
  extra_experimental_features = ["ca-derivations"]
}
