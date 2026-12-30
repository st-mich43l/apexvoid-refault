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

  # Stops a plan that would destroy or replace it, for as long as this block
  # exists. A rename takes the block away: apply.sh covers that.
  lifecycle {
    prevent_destroy = true
  }
}
