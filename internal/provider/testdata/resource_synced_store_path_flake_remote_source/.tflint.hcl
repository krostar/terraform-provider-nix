# Acceptance-test fixture loaded by terraform-plugin-testing (provider injected via
# ProtoV6ProviderFactories); it intentionally omits terraform{} boilerplate and outputs.
rule "terraform_required_version" {
  enabled = false
}

rule "terraform_required_providers" {
  enabled = false
}

rule "terraform_unused_declarations" {
  enabled = false
}
