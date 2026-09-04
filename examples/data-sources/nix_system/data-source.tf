data "nix_system" "current" {}

output "system" {
  value = data.nix_system.current.system
}
