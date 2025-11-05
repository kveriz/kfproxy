package init

import (
	"fmt"
	"io"
	"log"
	"maps"
	"os"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	models "github.com/kveriz/kfproxy/internal"
	"gopkg.in/yaml.v3"
)

type KFConfig struct {
	CFG *kafka.ConfigMap
}

type Config map[string]KFConfig

func newAppConfig(config string) *models.App {
	propFile, err := os.Open(config)

	if err != nil {
		log.Fatal(err)
	}

	defer propFile.Close()

	content, err := io.ReadAll(propFile)

	if err != nil {

	}

	app := &models.App{}

	if err = yaml.Unmarshal(content, &app); err != nil {
		log.Fatalf("Read file error: %v", err)
	}
	log.Println(app)

	return app
}

func New(config string) map[string]map[string]KFConfig {
	cfg := newAppConfig(config)

	consumers := make([]KFConfig, 0)
	producers := make([]KFConfig, 0)

	configs := make(map[string]map[string]KFConfig)

	for k, v := range cfg.App.Instances {
		// create temp map
		t := maps.Clone(cfg.App.Common.Config)

		// override existing values in temp map
		maps.Copy(t, v.Config)

		// replace particular instance config into merged one
		cfg.App.Instances[k] = models.Instance{
			Config: t,
		}

		// log.Println(t)
		// t = cfg.App.Common.Config
		consumer := newKafkaConfig(cfg.App.Instances[k], "consumer")
		producer := newKafkaConfig(cfg.App.Instances[k], "producer")

		consumers = append(consumers, *consumer)
		producers = append(producers, *producer)

		configs[v.Name] = make(map[string]KFConfig)
		configs[v.Name]["consumer"] = *consumer
		configs[v.Name]["producer"] = *producer

		log.Println(consumers)
		log.Println(producers)
		log.Println(configs[v.Name]["consumer"])
		log.Println(configs[v.Name]["producer"])
	}

	// log.Println(cfg)
	log.Println(configs)

	// scanner := bufio.NewScanner(propFile)
	//
	// opts := make(map[string]any)
	//
	// if err := scanner.Err(); err != nil {
	// 	log.Fatal(err)
	// }
	//
	// for scanner.Scan() {
	// 	var prop []string
	//
	// 	if !strings.HasPrefix(scanner.Text(), "#") {
	// 		prop = strings.Split(scanner.Text(), "=")
	// 	}
	// 	key := prop[0]
	// 	value := prop[1]
	//
	// 	opts[key] = value
	// }
	//
	// log.Print("reading of config file is complete")

	return configs
}

func newKafkaConfig(i models.Instance, kind string) *KFConfig {
	cfg := &kafka.ConfigMap{}

	for k, v := range i.Config {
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
