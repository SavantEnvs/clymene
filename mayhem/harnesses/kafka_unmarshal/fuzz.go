package kafka_unmarshal

import (
	"github.com/Clymene-project/Clymene/plugin/storage/kafka"
)

// Fuzz decodes a Kafka message body with the metric (JSON, snappy+protobuf) and log (JSON) unmarshallers.
// ProtobufUnmarshaller.UnmarshalLog is documented to panic ("not supported") so it is not called.
func Fuzz(data []byte) int {
	_, e1 := kafka.NewJSONUnmarshaller().Unmarshal(data)
	_, e2 := kafka.NewJSONUnmarshaller().UnmarshalLog(data)
	_, e3 := kafka.NewProtobufUnmarshaller().Unmarshal(data)
	if e1 != nil && e2 != nil && e3 != nil {
		return -1
	}
	return 0
}
