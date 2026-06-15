terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.46.0"
    }
    kubectl = {
      source  = "gavinbunney/kubectl"
      version = "~> 1.19"
    }
  }

  backend "s3" {
    region = "sa-east-1"
    bucket = "terraform-states-ex684"
    key    = "85tcc2"
  }
}

provider "aws" {
  region     = "sa-east-1"
}