package kafka

import (
	"context"
	"encoding/json"
	"time"

	"github.com/IBM/sarama"
	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/ai"
)

// ThreatEvent is the message published to the Kafka threat-events topic.
type ThreatEvent struct {
	CameraID   string    `json:"camera_id"`
	Label      string    `json:"label"`
	Confidence float64   `json:"confidence"`
	DetectedAt time.Time `json:"detected_at"`
}

type Producer struct {
	sync  sarama.SyncProducer
	topic string
}

func NewProducer(brokers []string, topic string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true
	cfg.Producer.RequiredAcks = sarama.WaitForLocal
	cfg.Producer.Retry.Max = 3
	cfg.Producer.Compression = sarama.CompressionSnappy

	p, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}
	return &Producer{sync: p, topic: topic}, nil
}

func (p *Producer) PublishThreat(_ context.Context, resp *ai.FrameResponse) error {
	event := ThreatEvent{
		CameraID:   resp.CameraID,
		Label:      resp.Label,
		Confidence: resp.Confidence,
		DetectedAt: time.Now(),
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, _, err = p.sync.SendMessage(&sarama.ProducerMessage{
		Topic: p.topic,
		Key:   sarama.StringEncoder(resp.CameraID),
		Value: sarama.ByteEncoder(payload),
	})
	return err
}

func (p *Producer) Close() error { return p.sync.Close() }
