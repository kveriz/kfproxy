package client

import (
	"fmt"
	"log"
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
		cfg.SetKey(k, v)
	}

	if kind == "consumer" {
		if v, ok := os.LookupEnv("CONSUME_FROM_BEGIN"); !ok {
			if v == "true" {
				cfg.SetKey("enable.auto.commit", "false")
				cfg.SetKey("auto.offset.reset", "earliest")
			}
		}

		var groupId string

		if lookup, ok := os.LookupEnv("CONSUMER_GROUP_ID"); !ok {
			groupId = "kfproxy-1"
		} else {
			groupId = lookup
		}
		cfg.SetKey("enable.partition.eof", "true")
		cfg.SetKey("group.id", groupId)
	}
	log.Printf("%s config", kind)

	for k, v := range *cfg {
		fmt.Println(k, v)
	}

	return &KFConfig{
		CFG: cfg,
	}
}
