resource "aws_amplify_domain_association" "this" {
  app_id      = aws_amplify_app.this.id
  domain_name = var.domain_name

  dynamic "sub_domain" {
    for_each = var.sub_domains
    content {
      branch_name = lookup(sub_domain.value, "branch_name", aws_amplify_branch.this.branch_name)
      prefix      = sub_domain.value.prefix
    }
  }
}