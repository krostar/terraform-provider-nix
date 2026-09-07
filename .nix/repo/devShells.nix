{
  deps,
  pkgs,
  ...
}:
deps.synergy.result.devShells.harmony.go.overrideAttrs (old: {
  nativeBuildInputs =
    (old.nativeBuildInputs or [])
    ++ (with pkgs; [
      # Provide upstream Nix on PATH so the CLI-backed tests exercise the same
      # implementation as CI. Without this the tests pick up whatever `nix` the
      # host ships (e.g. Lix), whose `nix path-info --json` output shape differs.
      nix
      opentofu
      terraform
      tflint
      terraform-plugin-docs
    ]);
})
