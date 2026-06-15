variable "name" {
  description = "The name of the VPC."
  type        = string
}

variable "cidr" {
  type        = string
  default     = "10.0.0.0/16"
  description = "The CIDR block for the VPC."
}

variable "azs" {
  type        = list(string)
  description = "A list of availability zones in which to create subnets."
}

variable "private_subnets" {
  type        = list(string)
  description = "A list of CIDR blocks for the private subnets."
}

variable "public_subnets" {
  type        = list(string)
  description = "A list of CIDR blocks for the public subnets."
}

variable "enable_nat_gateway" {
  type        = bool
  default     = false
  description = "Whether to create a NAT Gateway for the private subnets."
}

variable "enable_vpn_gateway" {
  type        = bool
  default     = false
  description = "Whether to create a VPN Gateway for the VPC."
}

variable "tags" {
  type        = map(string)
  description = "A map of tags to assign to the VPC and its resources."
}
