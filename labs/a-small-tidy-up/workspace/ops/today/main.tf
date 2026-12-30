terraform {
  backend "local" {
    path = "/state/live.tfstate"
  }
  required_providers {
    postgresql = {
      source  = "cyrilgdn/postgresql"
      version = "1.27.0"
    }
  }
}

variable "db_host" {
  type = string
}

provider "postgresql" {
  host     = var.db_host
  username = "postgres"
  password = "lab"
  sslmode  = "disable"
}

resource "postgresql_role" "app" {
  name     = "library_app"
  login    = true
  password = "lab"
}

resource "postgresql_database" "library" {
  name  = "library"
  owner = postgresql_role.app.name
}
