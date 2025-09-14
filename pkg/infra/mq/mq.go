package mq

import (
	err "github.com/ljcnh/cronjob/pkg/infra/error"
	"github.com/ljcnh/cronjob/pkg/infra/mq/iface"
	"github.com/ljcnh/cronjob/pkg/infra/mq/rocketmq"

	"github.com/spf13/viper"
)

func CreateMQClient(mqType string) (iface.IClient, error) {
	if mqType == "" {
		mqType = viper.GetString("mq.type")
	}
	switch mqType {
	case "rocketmq":
		return rocketmq.NewClient(rocketmq.DefaultConfig())
	default:
		return nil, err.ErrMQTypeNotSupported
	}
}
