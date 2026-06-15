variable "project_name" {
  description = "The name of the project in Amplify"
}

variable "repository_url" {
  description = "The URL of the GitHub repository to connect to Amplify"
}

variable "branch_name" {
  description = "The name of the branch to deploy in Amplify"
  default     = "main"
}

variable "domain_name" {
  description = "The custom domain name to associate with the Amplify app"
}

variable "sub_domains" {
  description = "Subdomains to associate with the Amplify app, each with a branch and prefix"
  type = list(object({
    branch_name = string
    prefix      = string
  }))
  default = [
    {
      branch_name = "main"
      prefix      = ""
    }
  ]
}

variable "environment_variables" {
  description = "A map of environment variables to set in the Amplify app"
  type        = map(string)
  default     = {}
}

variable "build_spec" {
  description = "The build specification for the Amplify app"
  default     = <<-EOT
    version: 0.1
    frontend:
      phases:
        preBuild:
          commands:
            - yarn install
        build:
          commands:
            - yarn run build
      artifacts:
        baseDirectory: build
        files:
          - '**/*'
      cache:
        paths:
          - node_modules/**/*
  EOT
}
