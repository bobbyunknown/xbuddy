// Desired schema is generated from GORM models via atlas-provider-gorm.
// Runtime still uses GORM AutoMigrate; Atlas tracks migrations for review/apply.
data "external_schema" "gorm" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "./db/gormschema",
  ]
}

// Override target: DATABASE_URL=sqlite://path/to.db make migrate-status
env "gorm" {
  src = data.external_schema.gorm.url
  url = getenv("DATABASE_URL")
  dev = "sqlite://file?mode=memory&_fk=1"
  migration {
    dir = "file://db/migrations"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
