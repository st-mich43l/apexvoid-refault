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

# Everything the lending records need, in one place.
module "records" {
  source = "./modules/records"
}

# These are the same objects under new addresses. Without this, the old ones are
# destroyed and empty ones are made in their place.
moved {
  from = postgresql_role.app
  to   = module.records.postgresql_role.owner
}

moved {
  from = postgresql_database.library
  to   = module.records.postgresql_database.loans
}
