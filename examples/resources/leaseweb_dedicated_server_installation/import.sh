# Importing never reinstalls the server: the first apply after the import only
# records the configuration in state. Changes after that reinstall as usual.
terraform import leaseweb_dedicated_server_installation.test 12345678
