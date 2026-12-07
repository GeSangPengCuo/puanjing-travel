package svc

import (
    "fmt"
    "log"
    "time"

    mysqlDriver "github.com/go-sql-driver/mysql"
    "github.com/redis/go-redis/v9"
    gormmysql "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "puanjing-travel/server/internal/config"
)

type ServiceContext struct {
    Config config.Config
    DB     *gorm.DB
    Redis  *redis.Client
}

func buildDSN(c config.Config) string {
    cfg := mysqlDriver.NewConfig()
    cfg.User = c.MySQL.User
    cfg.Passwd = c.MySQL.Password
    cfg.Net = "tcp"
    cfg.Addr = fmt.Sprintf("%s:%d", c.MySQL.Host, c.MySQL.Port)
    cfg.DBName = c.MySQL.DBName
    cfg.ParseTime = true
    cfg.Loc = time.Local
    cfg.Params = map[string]string{"charset": "utf8mb4"}
    return cfg.FormatDSN()
}

func NewServiceContext(c config.Config) *ServiceContext {
    var db *gorm.DB
    dsn := buildDSN(c)
    d, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Silent),
    })
    if err != nil {
        log.Printf("[warn] MySQL 连接失败: %v", err)
        db = nil
    } else {
        db = d
    }

    rdb := redis.NewClient(&redis.Options{
        Addr:     c.Redis.Addr,
        Password: c.Redis.Password,
        DB:       c.Redis.DB,
        DisableIdentity: true,
    })

    return &ServiceContext{Config: c, DB: db, Redis: rdb}
}