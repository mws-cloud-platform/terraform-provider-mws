resource "mws_vpc_network" "network" {
  network = var.network_name
}

resource "mws_vpc_subnet" "subnet" {
  subnet  = var.subnet_name
  network = mws_vpc_network.network.network
  cidr    = var.subnet_cidr
}

resource "mws_vpc_address" "internal_address" {
  address = var.internal_address_name
  network = mws_vpc_network.network.network
  subnet  = mws_vpc_subnet.subnet.metadata.id
}

resource "mws_vpc_service_endpoint" "example_service_endpoint" {
  service_endpoint = var.service_endpoint_name
  network          = mws_vpc_network.network.network

  metadata = {
    description  = "This is an example VPC Service Endpoint resource"
    display_name = "Example VPC Service Endpoint"
  }

  target = {
    object_storage = {}
  }

  address = {
    ref = mws_vpc_address.internal_address.metadata.id
  }
}

variable "network_name" {
  type        = string
  default     = "my-network"
  description = "VPC network name"
}

variable "subnet_name" {
  type        = string
  default     = "my-subnet"
  description = "Subnet name"
}

variable "subnet_cidr" {
  type        = string
  default     = "192.168.0.0/16"
  description = "CIDR for subnet"
}

variable "internal_address_name" {
  type        = string
  default     = "my-test-internal-address"
  description = "Internal address name"
}

variable "service_endpoint_name" {
  type        = string
  default     = "my-test-service-endpoint"
  description = "Service endpoint name"
}
