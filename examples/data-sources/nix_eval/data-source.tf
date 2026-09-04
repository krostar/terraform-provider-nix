# Evaluate a flake attribute.
data "nix_eval" "ssh_port" {
  installable = {
    flake_output = "${path.module}#nixosConfigurations.awesomeHost.config.services.openssh.ports"
  }
  apply_func = "builtins.head"
}

# Evaluate a raw nix expression.
data "nix_eval" "math" {
  installable = {
    expression = "1 + 1"
  }
}

output "ssh_port" { value = data.nix_eval.ssh_port.json }
output "math" { value = data.nix_eval.math.json }
