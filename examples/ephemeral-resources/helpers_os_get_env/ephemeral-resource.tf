terraform {
  required_version = ">= 1.10.0"
  required_providers {
    helpers = {
      source = "inventium-tech/helpers"
    }
    aws = {
      source = "hashicorp/aws"
    }
  }
}

ephemeral "helpers_os_get_env" "session_token" {
  name = "SESSION_TOKEN"
}

provider "aws" {
  region = "us-east-1"
  token  = ephemeral.helpers_os_get_env.session_token.value
}
