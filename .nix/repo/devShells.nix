{
  deps,
  pkgs,
  ...
}:
deps.synergy.result.devShells.harmony.go.overrideAttrs (old: {
  nativeBuildInputs =
    (old.nativeBuildInputs or [])
    ++ (with pkgs; [
      opentofu
      terraform
      tflint
      terraform-plugin-docs
    ]);
})
