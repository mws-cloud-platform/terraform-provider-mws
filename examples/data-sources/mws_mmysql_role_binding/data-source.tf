data "mws_mmysql_role_binding" "mysql_cluster_role_binding" {
  cluster      = "example-cluster"
  role_binding = "example-role-binding"
}
