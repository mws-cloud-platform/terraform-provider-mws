resource "mws_vpc_service_endpoint" "service_endpoint" {
  service_endpoint = "%s"
  network          = "%[2]s"

  target = {
    object_storage = {}
  }

  address = {
    ref = "%s"
  }
}
