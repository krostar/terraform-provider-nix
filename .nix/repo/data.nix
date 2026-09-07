{lib, ...}: {
  ci = {
    linters = {
      commitlint.enable = lib.mkForce false;
      golangci-lint = {
        enable = true;
        linters = {
          settings = {
            tagliatelle.case.rules.json = lib.mkForce "camel";
            gocritic.disabled-checks = ["initClause"];
          };
          exclusions = {
            rules = [
              {
                path = "internal/provider";
                linters = ["gocritic"];
                text = "hugeParam";
              }
              {
                path = "internal/nix";
                linters = ["iface"];
                text = "declared but not used within the package";
              }
              {
                path = "_test\\.go";
                linters = ["gocritic"];
                text = "dupOption";
              }
              {
                path = "_test\\.go";
                linters = ["govet"];
                text = "shadow";
              }
            ];
          };
        };
      };

      tflint.enable = true;
      tofu.enable = true;
      trivy.enable = true;
    };

    testers.go = {
      enable = true;
      timeout = lib.mkForce "5m";
    };
  };

  dev = {
    formatters.treefmt.programs.mdformat.excludes = ["docs/**"];

    just.recipes.generate-tfdocs = {
      enable = true;
      groups = ["terraform"];
      recipe = "tfplugindocs generate --provider-name nix";
    };
  };
}
