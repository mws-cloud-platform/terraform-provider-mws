resource "mws_mmysql_cluster" "cluster" {
  cluster = "%s"
  version = "8.4"
  active  = true

  metadata = {
    display_name = "Standalone MySQL Cluster"
    description  = "A standalone MySQL cluster"
  }

  endpoints = [
    {
      name    = "primary-endpoint"
      network = "%s"
      primary_addresses = [
        {
          ref = "%s"
        }
      ]
    }
  ]

  instance_template = {
    vm_type = "vmTypes/base-2-4"
    disk = {
      size = "20GB"
      type = "NETWORK_STANDARD_SSD"
    }
  }

  instances = [
    {
      count = 1
      zone  = "ru-central1-a"
    }
  ]

  backup = {
    retain_period_days = 7
    daily = {
      hour = 2
    }
  }

  maintenance_window = {
    weekly = {
      days = ["SUNDAY"]
      hour = 4
    }
  }
}
