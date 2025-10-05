locals {
  pg_host     = getenv("POSTGRES_HOST")
  pg_port     = getenv("POSTGRES_PORT")
  pg_user     = getenv("POSTGRES_USER")
  pg_password = getenv("POSTGRES_PASSWORD")
  pg_database = getenv("POSTGRES_DATABASE")
  
  db_url = format(
    "postgres://%s:%s@%s:%s/%s?sslmode=disable",
    local.pg_user,
    local.pg_password,
    local.pg_host,
    local.pg_port,
    local.pg_database
  )
}

data "external_schema" "gorm" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "ariga.io/atlas-provider-gorm",
    "load",
    "--path", "./internal/domain/models",
    "--dialect", "postgres",
  ]
}

data "composite_schema" "app" {
  schema "public" {
    url = "file://sql/pre_schema.sql"
  }

  schema "public" {
    url = data.external_schema.gorm.url 
  }
  
  schema "public" {
    url = "file://sql/post_schema.sql"
  }
}

# Development environment
env "development" {
  src = data.composite_schema.app.url
  url = local.db_url
  dev = "docker://postgres/18/dev"
  
  migration {
    dir = "file://migrations"
    exclude = ["public.bases"]
  }
  
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}

# Staging environment
env "staging" {
  src = data.composite_schema.app.url
  url = local.db_url
  
  migration {
    dir = "file://migrations"
    # Require approval for destructive changes
    exec_order = "linear"
  }
  
  lint {
    review = ERROR
  }
}

# Production environment
env "production" {
  src = data.composite_schema.app.url
  url = local.db_url
  
  migration {
    dir = "file://migrations"
    # Require manual approval
    exec_order = "linear"
  }
  
  # Strict linting rules
  lint {
    destructive {
      error = true
    }
    review = ERROR
  }
}

# Linting policies
lint {
  # Detect destructive changes
  destructive {
    error = true
  }
  
  # Detect data-dependent changes
  data_depend {
    error = true
  }
}