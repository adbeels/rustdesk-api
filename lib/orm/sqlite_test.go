package orm

import (
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Las opciones de SqliteDSN deben llegar a sqlite en cada conexión del pool.
func TestSqliteDSNOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prueba.db")
	db, err := gorm.Open(sqlite.Open(SqliteDSN(path)), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(4)

	// Varias conexiones a la vez, para no medir solo la primera
	conns := make([]*gorm.DB, 0, 3)
	for i := 0; i < 3; i++ {
		tx := db.Begin()
		if tx.Error != nil {
			t.Fatal(tx.Error)
		}
		conns = append(conns, tx)
	}
	for i, tx := range conns {
		var mode string
		var sync, timeout int
		tx.Raw("PRAGMA journal_mode").Scan(&mode)
		tx.Raw("PRAGMA synchronous").Scan(&sync)
		tx.Raw("PRAGMA busy_timeout").Scan(&timeout)
		if mode != "wal" || sync != 1 || timeout != 10000 {
			t.Fatalf("conexión %d: journal_mode=%q synchronous=%d busy_timeout=%d; se esperaba wal, 1 (NORMAL), 10000",
				i, mode, sync, timeout)
		}
	}
	for _, tx := range conns {
		tx.Rollback()
	}
}
