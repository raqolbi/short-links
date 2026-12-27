#!/bin/sh
# Runs once, when the first database is made: the copy may come and fetch everything.
echo "host replication shop all scram-sha-256" >> "$PGDATA/pg_hba.conf"
