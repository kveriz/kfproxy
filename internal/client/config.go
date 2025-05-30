package client

import (
	"fmt"
	"os"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type KFConfig struct {
	CFG *kafka.ConfigMap
}

type Config map[string]KFConfig

func NewConfig(m map[string]interface{}, kind string) *KFConfig {
	cfg := &kafka.ConfigMap{}

	for k, v := range m {
		fmt.Println(k, v)
		cfg.SetKey(k, v)
	}

	if kind == "consumer" {
		if v, ok := os.LookupEnv("CONSUME_FROM_BEGIN"); !ok {
			if v == "true" {
				cfg.SetKey("enable.auto.commit", "false")
				cfg.SetKey("auto.offset.reset", "earliest")
			}
		}
		cfg.SetKey("enable.partition.eof", "true")
		cfg.SetKey("group.id", "kfproxy-1")
	}

	return &KFConfig{
		CFG: cfg,
	}
}
