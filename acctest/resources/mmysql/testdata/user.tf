resource "mws_mmysql_user" "user" {
  cluster          = "%s"
  user             = "%s"
  password         = "%s"
  password_version = 1
}
