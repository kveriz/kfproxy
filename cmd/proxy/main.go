package main

import (
	"flag"
	"fmt"
	"log"

	kafka "github.com/kveriz/kfproxy/internal/client"
	i "github.com/kveriz/kfproxy/internal/init"
	server "github.com/kveriz/kfproxy/internal/server"
)

var (
	port   string
	config string
)

func main() {
	flag.StringVar(&port, "port", ":8080", "Port to serve requests")
	flag.StringVar(&config, "config", "", "Config yaml path")
	flag.Parse()

	// conf, ok := os.LookupEnv("PRODUCER_CONFIG")
	//
	// if !ok {
	// 	conf = fmt.Sprintf("%s/producer.properties", os.Getenv("HOME"))
	// 	log.Print("try to use default config's location", conf)
	// }
	//
	// propFile, err := os.Open(conf)
	//
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// defer propFile.Close()
	//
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

	configs := i.New(config)

	s := server.New(port)

	go func() {
		for instance := range configs {
			pkf := kafka.NewProducer(configs[instance]["producer"])
			ckf := kafka.NewConsumer(configs[instance]["consumer"])

			s.RegisterHandler(fmt.Sprintf("/%s/publish", instance), pkf.Produce)
			s.RegisterHandler(fmt.Sprintf("/%s/publishWithHeaders", instance), pkf.ProduceWithHeaders)
			s.RegisterHandler(fmt.Sprintf("/%s/topicList", instance), ckf.GetTopics)
			s.RegisterHandler(fmt.Sprintf("/%s/getMessageByKey", instance), ckf.GetMessageByKey)
			s.RegisterHandler(fmt.Sprintf("/%s/getMessageByMdmId", instance), ckf.GetMessageByMdmId)
			s.RegisterHandler(fmt.Sprintf("/%s/flushStorage", instance), ckf.Flush)
			s.RegisterHandler(fmt.Sprintf("/%s/show", instance), ckf.Show)

			ckf.Consume("")

			log.Println(pkf.String())
		}
	}()

	// producerCfg := kafka.NewConfig(opts, "producer")
	// consumeCfg := kafka.NewConfig(opts, "consumer")
	// pkf := kafka.NewProducer(*producerCfg)
	// ckf := kafka.NewConsumer(*consumeCfg)
	//
	// ckf.Consume("")
	//
	// s.RegisterHandler("/publish", pkf.Produce)
	// s.RegisterHandler("/publishWithHeaders", pkf.ProduceWithHeaders)
	// s.RegisterHandler("/topicList", ckf.GetTopics)
	// s.RegisterHandler("/getMessageByKey", ckf.GetMessageByKey)
	// s.RegisterHandler("/getMessageByMdmId", ckf.GetMessageByMdmId)
	// s.RegisterHandler("/flushStorage", ckf.Flush)
	// s.RegisterHandler("/show", ckf.Show)

	s.Serve()
}
