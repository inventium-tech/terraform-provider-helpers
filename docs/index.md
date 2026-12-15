---
page_title: "Provider: Helpers"
---

# Helpers Provider

The Helpers Provider for Terraform offers functions and ephemeral resources for Terraform configurations.

The Helpers Provider functions complement the Terraform built-in functions and can be used to expand
the language capabilities. This provider does not manage infrastructure or provide data sources.

Provider functions require Terraform 1.8 or later; ephemeral resources require Terraform 1.10 or later.
Use the navigation to the left to read about available functions and ephemeral resources.

## Example Usage

Starting from Terraform 1.8 the providers can implement custom "functions" that can be used in the configuration.

Make sure you have the Helpers Provider declared inside the `required_providers {}` in the `terraform {}` block:

```terraform
terraform {
  required_providers {
    helpers = {
      source = "registry.terraform.io/inventium-tech/helpers"
    }
  }
}
```

## Function Syntax

In order to use the functions provided by the Helpers Provider, you need to use the following syntax:

`provider::helpers::<function_name>`

For example, to use the `object_set_value` function you would do it like the following:

```terraform
output "test_object_set_value" {
  value = provider::helpers::object_set_value(local.target_object, "key1", "new_value", "write_all")
}
```
