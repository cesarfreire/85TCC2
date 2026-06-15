## Global
module "vpc" {
  source = "./envs/global/vpc"

  name            = "cesar-vpc"
  cidr            = "10.0.0.0/16"
  azs             = ["sa-east-1a", "sa-east-1b"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24"]

  enable_nat_gateway = true
  enable_vpn_gateway = false

  tags = {
    environment = "production"
  }
}


module "ecr_repos" {
  source = "./envs/global/ecr"

  region       = "sa-east-1"
  bucket       = "terraform-states-ex684"
  github_repos = ["cesarfreire/agendador-backend"]

}


module "github_oidc" {
  source = "./envs/global/iam"

  region       = "sa-east-1"
  bucket       = "terraform-states-ex684"
  github_repos = ["cesarfreire/85TCC2"]
}

###

## Production

# Kubernetes
module "eks_prod" {
  source = "./envs/production/eks"

  eks_cluster_name        = "cesar-eks-cluster"
  eks_version             = "1.35"
  terraform_s3_bucket     = "terraform-states-ex684"
  region                  = "sa-east-1"
  env = "production"

  general_nodes_count     = 1
  general_nodes_ec2_types = ["t3.medium"]

  vpc_id = module.vpc.vpc_id
  subnet_ids = module.vpc.private_subnets
}

# Amplify (frontend)
module "amplify_prod" {
  source = "./envs/production/amplify"

  project_name    = "agendador-frontend"
  repository_url  = "https://github.com/cesarfreire/85TCC2"
  build_spec = <<-EOT
    version: 1
    applications:
      - frontend:
          phases:
            preBuild:
              commands:
                - npm install
            build:
              commands:
                - npm run build
          artifacts:
            baseDirectory: dist
            files:
              - '**/*'
          cache:
            paths:
              - node_modules/**/*
        appRoot: frontend
  EOT
  environment_variables = {
    ENV = "production",
    AMPLIFY_DIFF_DEPLOY = "false",
    AMPLIFY_MONOREPO_APP_ROOT = "frontend",
    VITE_API_BASE_URL = "https://api.cesarfreire.com.br"
  }

  domain_name = "cesarfreire.com.br"
  sub_domains = [
    {
      branch_name = "main",
      prefix      = "agendador"
    }
  ]
}