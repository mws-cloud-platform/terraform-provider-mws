resource "mws_mmysql_role_binding" "role_binding" {
  cluster      = "%s"
  role_binding = "%s"
  user_id      = "%s"
  database_id  = "%s"
  role         = "ALL_PRIVILEGES"
}
