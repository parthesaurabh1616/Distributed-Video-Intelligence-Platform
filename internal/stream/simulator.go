package stream

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

// Frame represents a single video frame captured from a camera.
type Frame struct {
	CameraID  string
	Data      []byte
	Timestamp time.Time
}

// Simulator emits mock frames from N concurrent camera goroutines.
type Simulator struct {
	cameraCount int
	out         chan Frame
}

func NewSimulator(cameraCount, bufSize int) *Simulator {
	return &Simulator{
		cameraCount: cameraCount,
		out:         make(chan Frame, bufSize),
	}
}

func (s *Simulator) Frames() <-chan Frame { return s.out }

// Run spawns one goroutine per camera. Each streams at ~30 fps.
func (s *Simulator) Run(ctx context.Context) {
	for i := range s.cameraCount {
		go s.runCamera(ctx, fmt.Sprintf("cam-%04d", i))
	}
}

func (s *Simulator) runCamera(ctx context.Context, id string) {
	ticker := time.NewTicker(33 * time.Millisecond) // ~30 fps
	defer ticker.Stop()

	buf := make([]byte, 1024) // 1 KB mock frame payload
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			rand.Read(buf) //nolint:errcheck
			select {
			case s.out <- Frame{CameraID: id, Data: buf, Timestamp: t}:
			default:
				// drop frame under backpressure — intentional
			}
		}
	}
}
