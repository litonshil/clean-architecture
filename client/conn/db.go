package conn

import (
	"fmt"
	"identity/config"
	"log/slog"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB

func ConnectDB() {
	masterConf := config.DB().Master

	slog.Info("connecting to mysql at ", masterConf.Host, ":", masterConf.Port, "...")
	logMode := logger.Silent
	if masterConf.Debug {
		logMode = logger.Info
	}

	masterDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
		masterConf.Username, masterConf.Password, masterConf.Host, masterConf.Port, masterConf.Name)

	slog.Info(masterDSN)
	dB, err := gorm.Open(mysql.Open(masterDSN), &gorm.Config{
		PrepareStmt: masterConf.PrepareStmt,
		Logger:      logger.Default.LogMode(logMode),
	})
	if err != nil {
		panic(err)
	}

	//dB.Use(dbresolver.Register(dbresolver.Config{
	//	Replicas: []gorm.Dialector{
	//		mysql.Open(replicaDSN),
	//	},
	//	Policy: dbresolver.RandomPolicy{},
	//}))

	sqlDb, err := dB.DB()
	if err != nil {
		panic(err)
	}

	if masterConf.MaxIdleConn != 0 {
		sqlDb.SetMaxIdleConns(masterConf.MaxIdleConn)
	}
	if masterConf.MaxOpenConn != 0 {
		sqlDb.SetMaxOpenConns(masterConf.MaxOpenConn)
	}
	if masterConf.MaxLifeTime != 0 {
		sqlDb.SetConnMaxLifetime(masterConf.MaxLifeTime * time.Second)
	}

	db = dB
	slog.Info("mysql connection successful...")
}

func Db() *gorm.DB {
	return db
}
