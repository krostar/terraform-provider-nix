{
  inputs = {
    nixpkgs.follows = "synergy/nixpkgs";
    synergy.url = "github:krostar/synergy";
  };

  outputs = {
    nixpkgs,
    synergy,
    ...
  } @ inputs:
    synergy.lib.mkFlake {
      inherit inputs;
      src = ./.nix;
      eval = {lib, ...}: {
        synergy = {
          mkPkgsForSystem = system: (builtins.import nixpkgs {
            inherit system;
            config.allowUnfreePredicate = pkg:
              builtins.elem (lib.getName pkg) [
                "terraform"
              ];
          });

          restrictDependenciesUnits.synergy = ["harmony" "krostar"];
        };
      };
    };
}
