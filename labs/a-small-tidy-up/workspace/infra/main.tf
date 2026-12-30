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
