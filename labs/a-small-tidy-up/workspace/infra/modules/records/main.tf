terraform {
  required_providers {
    postgresql = {
      source = "cyrilgdn/postgresql"
    }
  }
}

resource "postgresql_role" "owner" {
  name     = "library_app"
  login    = true
  password = "lab"
}

resource "postgresql_database" "loans" {
  name  = "library"
  owner = postgresql_role.owner.name
}
