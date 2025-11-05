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
	"github.com/kveriz/kfproxy/internal/server"

	i "github.com/kveriz/kfproxy/internal/init"

	u "github.com/google/uuid"
)

type Producer struct {
	producer *kafka.Producer
}

func NewProducer(c i.KFConfig) *Producer {
	producer, err := kafka.NewProducer(c.CFG)

	if err != nil {
		log.Fatal(err)
	}

	return &Producer{
		producer: producer,
	}
}

func (c *Producer) String() string {
	return c.producer.String()
}

func (c *Producer) ProduceWithHeaders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}

	serverError := func(text string, e error) {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(text, e)
	}

	var uuid u.UUID
	var err error

	if uuid, err = u.NewUUID(); err != nil {
		serverError("uuid creation error:", err)
	}

	topics := r.Header["Topicname"]

	body := make([]byte, 0)
	defer r.Body.Close()

	if body, err = io.ReadAll(r.Body); err != nil {
		serverError("read request body error:", err)
	}

	value := make(map[string]interface{})

	if err = json.Unmarshal(body, &value); err != nil {
		serverError("body decode error:", err)
	}

	var payload []byte
	var headers []kafka.Header

	for _, v := range value {
		switch t := v.(type) {
		case map[string]any:
			if payload, err = json.Marshal(t); err != nil {
				serverError("encode value error:", err)
			}
		case []any:
			headers = getHeaders(t)
		}
	}

	message := &kafka.Message{
		Value:   payload,
		Headers: headers,
	}

	var hdr []byte
	header := make(map[string]interface{})

	if res, ok := value["header"]; ok {
		if hdr, err = json.Marshal(res); err != nil {
			serverError("encode header error:", err)
		}
		if err = json.Unmarshal(hdr, &header); err != nil {
			serverError("decode header error:", err)
		}
	}

	var key string

	if k, ok := header["requestId"]; ok {
		key = fmt.Sprintf("%s", k)
		log.Printf("\"requestId\" header key exists. Using its value as message key: %s", key)
	} else if k, ok := value["requestId"]; ok {
		key = fmt.Sprintf("%s", k)
		log.Printf("\"requestId\" value key exists. Using its value as message key: %s", key)

	} else {
		key = uuid.String()
		log.Println("Generate uuid for message key")
	}

	if err := c.produceMessage(topics, key, *message); err != nil {
		log.Fatal(err)
	}

	m := make(map[string]any)

	m["topics"] = topics
	m["key"] = key

	t := &server.Response{
		Resp: m,
	}

	resp, err := json.Marshal(t)

	if err != nil {
		log.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
}

func (c *Producer) Produce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}

	serverError := func(text string, e error) {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(text, e)
	}

	var uuid u.UUID
	var err error

	if uuid, err = u.NewUUID(); err != nil {
		serverError("uuid creation error:", err)
	}

	topics := r.Header["Topicname"]

	body := make([]byte, 0)
	defer r.Body.Close()

	if body, err = io.ReadAll(r.Body); err != nil {
		serverError("read request body error:", err)
	}

	value := make(map[string]interface{})

	if err = json.Unmarshal(body, &value); err != nil {
		serverError("body decode error:", err)
	}

	var hdr []byte
	header := make(map[string]interface{})

	if res, ok := value["header"]; ok {
		if hdr, err = json.Marshal(res); err != nil {
			serverError("encode header error:", err)
		}
		if err = json.Unmarshal(hdr, &header); err != nil {
			serverError("decode header error:", err)
		}
	}
	message := &kafka.Message{
		Value: body,
	}

	var key string

	if k, ok := header["requestId"]; ok {
		key = fmt.Sprintf("%s", k)
		log.Printf("\"requestId\" header key exists. Using its value as message key: %s", key)
	} else if k, ok := value["requestId"]; ok {
		key = fmt.Sprintf("%s", k)
		log.Printf("\"requestId\" value key exists. Using its value as message key: %s", key)

	} else {
		key = uuid.String()
		log.Println("Generate uuid for message key")
	}

	if err := c.produceMessage(topics, key, *message); err != nil {
		log.Fatal(err)
	}

	m := make(map[string]any)

	m["topics"] = topics
	m["key"] = key

	t := &server.Response{
		Resp: m,
	}

	resp, err := json.Marshal(t)

	if err != nil {
		log.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(resp)
}

// TODO
func hasHeaders(v map[string]any) ([]interface{}, bool) {
	for _, v := range v {
		switch t := v.(type) {
		case []interface{}:
			return t, true
		}
	}
	return nil, false
}

func getHeaders(h []interface{}) []kafka.Header {
	var headers []kafka.Header

	for _, value := range h {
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

	return headers
}

func (c *Producer) produceMessage(t []string, k string, m kafka.Message) (err error) {
	topics := strings.Split(t[0], ",")
	go func(t []string) {
		for i, _ := range t {
			topic := &kafka.TopicPartition{
				Topic:     &t[i],
				Partition: kafka.PartitionAny,
			}

			msg := &kafka.Message{
				TopicPartition: *topic,
				Value:          m.Value,
				Headers:        m.Headers,
				Key:            []byte(k),
				Timestamp:      time.Now(),
			}
			if err = c.producer.Produce(msg, nil); err != nil {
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

	return err
}

func (c *Producer) produce(t []string, k string, v map[string]any) error {
	var err error
	var payload []byte
	var headers []kafka.Header

	if payload, err = json.Marshal(v); err != nil {
		log.Fatal(err)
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
