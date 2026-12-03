resource "mws_mmysql_database" "database" {
  cluster             = "%s"
  database            = "%s"
  deletion_protection = false
}
