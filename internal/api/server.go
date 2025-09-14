package api

import (
	"github.com/ljcnh/cronjob/internal/api/job"
	"github.com/ljcnh/cronjob/pkg/infra/db"
	"github.com/spf13/viper"

	"github.com/gin-gonic/gin"
)

func InitServerAndStart(cfg string) {
	// 1. 加载配置
	confFile := "conf/config.yaml"
	if cfg != "" {
		confFile = cfg
	}
	viper.SetConfigFile(confFile)
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	// 初始化mysql
	err = db.InitMySQLClient()
	if err != nil {
		panic(err)
	}
	// TODO:
	// 若需要： 初始化redis + ES

	r := gin.Default()
	InitRouter(r)

	// 4. 启动服务
	// port := viper.GetString("api.server.port")
	r.Run("0.0.0.0:8080")
}

func InitRouter(r *gin.Engine) {
	// 1. gin.Default() 已经默认注册了 gin.Logger() 和 gin.Recovery() 中间件
	// 2. 注册路由
	v1 := r.Group("/api/v1")
	job.RegisterJobRoutes(v1)
}
