data "leaseweb_network_equipments" "all" {}

data "leaseweb_network_equipments" "rack" {
  private_rack_id = "11111"
}
