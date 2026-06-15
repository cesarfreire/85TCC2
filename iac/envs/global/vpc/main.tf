module "vpc" {
  source = "terraform-aws-modules/vpc/aws"

  name = var.name
  cidr = var.cidr

  azs = var.azs

  private_subnets = var.private_subnets
  private_subnet_tags = {
    Name                              = "${var.name}-private-subnet"
    type                              = "private"
    "kubernetes.io/role/internal-elb" = 1
  }

  public_subnets = var.public_subnets
  public_subnet_tags = {
    Name                     = "${var.name}-public-subnet"
    type                     = "public"
    "kubernetes.io/role/elb" = 1
  }

  enable_nat_gateway = var.enable_nat_gateway
  enable_vpn_gateway = var.enable_vpn_gateway


  tags = merge(
    {
      Name      = var.name,
      terraform = "true"
    },
    var.tags
  )
}