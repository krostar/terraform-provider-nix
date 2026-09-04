# Terraform Provider Nix

**This is a proof of concept; it is not extensively tested and things may change in backwards-incompatible ways.**

> [!WARNING]
> Releases after `v0.0.8` are **not** backward compatible with it: the resources and data sources
> have been reworked (renamed, with reshaped schemas), so existing state must be recreated or migrated.
> The provider is expected to be stable, aka without any breaking changes, from `v1.0.0` onward.

A Terraform provider to build [Nix](https://nixos.org) installables and copy store paths, driven
by the `nix` CLI. It lets Terraform build a derivation, read the resulting store paths, copy
closures between stores, and evaluate Nix expressions.

## Requirements

- `nix` available on `PATH` (or set `nix_bin_path`). The `nix-command` and `flakes` experimental
  features are enabled automatically by the provider; extra features can be added with
  `extra_experimental_features`.

## Provider surface

Resources:

- `nix_local_store_path` — build an installable locally and expose its output store paths.
- `nix_synced_store_path` — copy a store path closure between two Nix stores.

Data sources:

- `nix_eval` — evaluate a Nix expression or installable and return its JSON value.
- `nix_system` — return the current Nix system double (e.g. `x86_64-linux`).

See the [`docs/`](./docs) directory (tfdoc generated) for the full schema of each resource and data source.

## Installable

Some resources and data source take an `installable` block. Exactly one of its fields must be set:

```terraform
installable = { flake_output = "nixpkgs#hello" } # a flake output
installable = { file = "./default.nix" }         # a nix file
installable = { store_path = "/nix/store/…" }     # a store path
installable = { expression = "1 + 1" }           # a raw expression
```

## Usage

```terraform
terraform {
  required_providers {
    nix = {
      source = "krostar/nix"
    }
  }
}

provider "nix" {}

# Build a derivation and use its output store path.
resource "nix_local_store_path" "hello" {
  installable = { flake_output = "nixpkgs#hello" }
}

output "hello_out" {
  value = nix_local_store_path.hello.store_paths["out"]
}

# Copy the closure to another store.
resource "nix_synced_store_path" "cache" {
  installable = { store_path = nix_local_store_path.hello.store_paths["out"] }
  to_store    = { url = "file:///var/cache/nix" }
}

# Evaluate an expression.
data "nix_eval" "math" {
  installable = { expression = "1 + 1" }
}
```

### Building a flake output (NixOS example)

Given a flake exposing `nixosConfigurations.awesomeHost`, build any of its attributes by pointing
`flake_output` at the attribute path:

```terraform
resource "nix_local_store_path" "toplevel" {
  installable = {
    flake_output = "${path.module}#nixosConfigurations.awesomeHost.config.system.build.toplevel"
  }
}
```

`nix_local_store_path.<name>.store_paths` is a map of output name (`out`, `dev`, …) to store
path, and `derivation` is the built `.drv`.

## Behavior notes

### Building vs evaluating

`nix_local_store_path` **builds** the installable (it runs `nix build`, which can be slow). A
derivation and its output paths are computed from the Nix inputs, so they are known without
realizing the build (see [Nix store paths](https://nixos.org/guides/nix-pills/18-nix-store-paths.html));
building is what makes the outputs actually exist in the store for other resources to consume.

### Refresh and drift

On refresh, `nix_local_store_path` checks with `nix path-info` whether the derivation and its
output store paths are still valid (they may have been garbage-collected) and reports this through
`derivation_is_valid` and `store_paths_are_valid`. This surfaces the drift but does **not** rebuild
automatically; recreate the resource (e.g. `terraform apply -replace=…`) to rebuild a
garbage-collected path.

By default the resource is left as-is when the installable would now evaluate to a different
derivation (e.g. an upstream flake input changed). Set `recompute_installable_after_creation = true`
to re-evaluate the installable on refresh and recreate the resource when the resulting derivation
changes.

### Delete is a no-op

Deleting a resource does not remove anything from the Nix store; cleaning store paths has consequences
beyond Terraform. Use `nix-collect-garbage`, or configure Nix to collect garbage automatically.

## How it works

The provider shells out to the `nix` CLI, passing each argument as a distinct process argument
(no shell is involved), and never writes to your `flake.lock`. The commands used are:

```sh
nix build
nix copy
nix eval
nix path-info
```

## Development

This repository uses a Nix flake and [`just`](https://github.com/casey/just) recipes, available inside `nix develop`:

```sh
just ci               # run everything the ci is running
just lint-go          # golangci-lint + govulncheck
just test-go          # go tests
just generate-tfdocs  # regenerate docs/ with tfplugindocs
just fmt              # format the tree (treefmt)
```
