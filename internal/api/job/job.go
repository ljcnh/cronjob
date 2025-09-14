package job

import (
	"github.com/gin-gonic/gin"
	"github.com/ljcnh/cronjob/internal/api/job/router"
)

func RegisterJobRoutes(r *gin.RouterGroup) {
	router.NewJobRouter().RegisterJobRoutes(r)
}
