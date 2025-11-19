package main

import (
	"log"
	"migration-project/config"
	"migration-project/db"
	"migration-project/migrate"
)

func main() {
	config.InitConfig()
	cfg := config.NewConfig()

	emrDB, err := db.ConnectDB(cfg.GetEmrDSN())
	if err != nil {
		log.Fatal("Failed connect to EMR Db:", err)
	}

	simrsDB, err := db.ConnectDB(cfg.GetSimrsDSN())
	if err != nil {
		log.Fatal("Failed connect to SIMRS Db:", err)
	}

	err = migrate.MigratePatients(emrDB, simrsDB)
	if err != nil {
		log.Fatal("Failed migration:", err)
	}
}
