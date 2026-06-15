resource "aws_amplify_app" "this" {
  name       = var.project_name
  repository = var.repository_url

  build_spec = var.build_spec

  # The default rewrites and redirects added by the Amplify Console.
  custom_rule {
    source = "/<*>"
    status = "404-200"
    target = "/index.html"
  }

  environment_variables = merge({
  }, var.environment_variables)
}