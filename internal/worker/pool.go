package worker

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/ai"
	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/kafka"
	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/metrics"
	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/redisstore"
	"github.com/parthesaurabh1616/distributed-video-intelligence/internal/stream"
)

// Pool is a bounded goroutine pool that drains the frame channel.
// Each worker calls the AI service, writes state to Redis, and
// publishes threat events to Kafka.
type Pool struct {
	size     int
	frames   <-chan stream.Frame
	ai       *ai.Client
	producer *kafka.Producer
	store    *redisstore.Store
	log      *zap.Logger
}

func New(
	size int,
	frames <-chan stream.Frame,
	ai *ai.Client,
	producer *kafka.Producer,
	store *redisstore.Store,
	log *zap.Logger,
) *Pool {
	return &Pool{size: size, frames: frames, ai: ai, producer: producer, store: store, log: log}
}

// Run starts size worker goroutines and returns immediately.
func (p *Pool) Run(ctx context.Context) {
	for range p.size {
		go p.work(ctx)
	}
}

func (p *Pool) work(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case f := <-p.frames:
			p.process(ctx, f)
		}
	}
}

func (p *Pool) process(ctx context.Context, f stream.Frame) {
	start := time.Now()

	tCtx, cancel := context.WithTimeout(ctx, 45*time.Millisecond)
	defer cancel()

	resp, err := p.ai.Analyze(tCtx, ai.FrameRequest{
		CameraID:  f.CameraID,
		Timestamp: f.Timestamp.UnixMilli(),
	})
	if err != nil {
		metrics.InferenceErrors.Inc()
		p.log.Warn("inference error", zap.String("camera", f.CameraID), zap.Error(err))
		return
	}

	latencyMs := float64(time.Since(start).Milliseconds())
	metrics.InferenceLatency.Observe(latencyMs)
	metrics.FramesProcessed.Inc()

	p.store.SetCameraState(ctx, f.CameraID, resp.ThreatDetected)

	if resp.ThreatDetected {
		metrics.ThreatsDetected.Inc()
		if err := p.producer.PublishThreat(ctx, resp); err != nil {
			p.log.Error("kafka publish failed", zap.String("camera", f.CameraID), zap.Error(err))
			return
		}
		p.log.Info("threat published",
			zap.String("camera", f.CameraID),
			zap.String("label", resp.Label),
			zap.Float64("confidence", resp.Confidence),
			zap.Float64("latency_ms", latencyMs),
		)
	}
}
