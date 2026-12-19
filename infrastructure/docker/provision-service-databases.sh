#!/bin/sh
set -eu

bootstrap_database() {
  db="$1"
  tables="$2"
  exists="$(psql -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc "SELECT 1 FROM pg_database WHERE datname = '$db'")"
  if [ "$exists" != "1" ]; then
    psql -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -c "CREATE DATABASE \"$db\""
  fi

  psql -h postgres -U "$POSTGRES_USER" -d "$db" -v ON_ERROR_STOP=1 -c     "CREATE TABLE IF NOT EXISTS nexus_service_bootstrap (id TEXT PRIMARY KEY, completed_at TIMESTAMPTZ NOT NULL DEFAULT now())"
  completed="$(psql -h postgres -U "$POSTGRES_USER" -d "$db" -Atc "SELECT 1 FROM nexus_service_bootstrap WHERE id = 'legacy-shared-v1'")"
  if [ "$completed" = "1" ]; then
    return
  fi

  table_args=""
  for table in $(printf '%s' "$tables" | tr ',' ' '); do
    found="$(psql -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atc "SELECT to_regclass('public.$table') IS NOT NULL")"
    if [ "$found" = "t" ]; then
      table_args="$table_args --table=$table"
    fi
  done
  dump="$(mktemp)"
  if [ -n "$table_args" ]; then
    # Table names are a fixed allowlist above, so word splitting forms pg_dump flags.
    pg_dump -h postgres -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges $table_args > "$dump"
  fi
  psql -h postgres -U "$POSTGRES_USER" -d "$db" -v ON_ERROR_STOP=1 -f "$dump"
  rm -f "$dump"
  psql -h postgres -U "$POSTGRES_USER" -d "$db" -v ON_ERROR_STOP=1 -c     "INSERT INTO nexus_service_bootstrap (id) VALUES ('legacy-shared-v1') ON CONFLICT (id) DO NOTHING"
}

bootstrap_database nexus_auth auth_users
bootstrap_database nexus_user profiles,addresses
bootstrap_database nexus_catalog categories,products
bootstrap_database nexus_inventory inventory
bootstrap_database nexus_order orders,order_items
bootstrap_database nexus_payment payments
bootstrap_database nexus_notification notifications
bootstrap_database nexus_cart ""
bootstrap_database nexus_search ""
bootstrap_database nexus_api_gateway ""
