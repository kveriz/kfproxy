package client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"

	"github.com/google/uuid"
)

type Producer struct {
	producer *kafka.Producer
}

func NewProducer(c KFConfig) *Producer {
	producer, err := kafka.NewProducer(c.CFG)

	if err != nil {
		log.Fatal(err)
	}

	return &Producer{
		producer: producer,
	}
}

func (c *Producer) Produce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}

	uuid, err := uuid.NewUUID()

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal(err)
	}

	topics := r.Header["Topicname"]

	body := make([]byte, 0)

	defer r.Body.Close()

	body, err = io.ReadAll(r.Body)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal(err)
	}

	value := make(map[string]interface{})

	err = json.Unmarshal(body, &value)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Fatal(err)
	}

	var key string

	hdr, err := json.Marshal(value["header"])

	if err != nil {
		log.Println(err)
	}

	header := make(map[string]interface{})
	err = json.Unmarshal(hdr, &header)

	if err != nil {
		log.Println(err)
	}

	if _, ok := header["requestId"]; ok {
		key = fmt.Sprintf("%s", header["requestId"])
		log.Printf("\"requestId\" header key exists. Using its value as message key: %s", key)
	} else if _, ok := value["requestId"]; ok {
		key = fmt.Sprintf("%s", value["requestId"])
		log.Printf("\"requestId\" value key exists. Using its value as message key: %s", key)

	} else {
		key = uuid.String()
		log.Println("Generate uuid for message key")
	}

	if err := c.produce(topics, key, value); err != nil {
		log.Fatal(err)
	}

	w.Write([]byte(fmt.Sprintf("Message was successfully published to topic %v with key %s", topics, key)))
}

func (c *Producer) produce(t []string, k string, v map[string]any) error {
	var err error
	var payload []byte
	var headers []kafka.Header

	for _, v := range v {
		switch t := v.(type) {
		case map[string]interface{}:
			if payload, err = json.Marshal(t); err != nil {
				log.Fatal(err)
			}
		case []interface{}:
			for _, value := range t {
				switch v := value.(type) {
				case map[string]any:
					key := v["key"]
					val := v["value"]
					h := kafka.Header{
						Key:   key.(string),
						Value: []byte(val.(string)),
					}
					headers = append(headers, h)
				}

			}
		}
	}

	topics := strings.Split(t[0], ",")
	go func(t []string) {
		for i, _ := range t {
			topic := &kafka.TopicPartition{
				Topic:     &t[i],
				Partition: kafka.PartitionAny,
			}

			msg := &kafka.Message{
				TopicPartition: *topic,
				Value:          payload,
				Headers:        headers,
				Key:            []byte(k),
				Timestamp:      time.Now(),
			}
			err = c.producer.Produce(msg, nil)
			if err != nil {
				log.Fatal(err)
			}
		}
	}(topics)

	go func() {
		for e := range c.producer.Events() {
			switch ev := e.(type) {
			case *kafka.Message:
				if ev.TopicPartition.Error != nil {
					log.Printf("Failed to deliver message: %v\n", ev.TopicPartition)
				} else {
					log.Printf("Successfully produced record to topic %s partition [%d] @ offset %v\n",
						*ev.TopicPartition.Topic, ev.TopicPartition.Partition, ev.TopicPartition.Offset)
				}
			}
		}
	}()

	return nil
}
