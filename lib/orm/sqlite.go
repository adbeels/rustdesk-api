package orm

import (
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

type SqliteConfig struct {
	MaxIdleConns int
	MaxOpenConns int
}

// SqlitePath es la base de la API dentro del contenedor (volumen /app/data).
const SqlitePath = "./data/rustdeskapi.db"

// SqliteDSN agrega las opciones de sqlite que usa el fork adbeels:
//   - journal_mode=WAL: lectores y escritor no se bloquean y cada commit escribe al final del WAL en vez de
//     reescribir la base y su diario; es persistente en el archivo.
//   - synchronous=NORMAL: con WAL no hace fsync en cada commit, solo al pasar el WAL a la base. Un corte de luz
//     puede perder los últimos commits (latidos), pero la base no se corrompe.
//   - busy_timeout=10000: espera hasta 10 s un candado antes de dar «database is locked» (antes 5 s).
//
// Ver MANTENIMIENTO.md, ronda 5.
func SqliteDSN(path string) string {
	return path + "?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=10000"
}

func NewSqlite(sqliteConf *SqliteConfig, logwriter logger.Writer) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(SqliteDSN(SqlitePath)), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger: logger.New(
			logwriter, // io writer
			logger.Config{
				SlowThreshold:             time.Second, // Slow SQL threshold
				LogLevel:                  logger.Warn, // Log level
				IgnoreRecordNotFoundError: true,        // Ignore ErrRecordNotFound error for logger
				ParameterizedQueries:      true,        // Don't include params in the SQL log
				Colorful:                  true,
			},
		),
	})
	if err != nil {
		fmt.Println(err)
	}
	sqlDB, err2 := db.DB()
	if err2 != nil {
		fmt.Println(err2)
	}
	// SetMaxIdleConns 设置空闲连接池中连接的最大数量
	sqlDB.SetMaxIdleConns(sqliteConf.MaxIdleConns)

	// SetMaxOpenConns 设置打开数据库连接的最大数量。
	sqlDB.SetMaxOpenConns(sqliteConf.MaxOpenConns)

	return db
}
