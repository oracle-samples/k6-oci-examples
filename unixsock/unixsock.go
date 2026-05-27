// Package unixsockoutput demonstrates a small k6 output extension that batches
// metric samples and streams them as JSON over a Unix domain socket.
package unixsockoutput

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/sirupsen/logrus"

	"go.k6.io/k6/metrics"
	"go.k6.io/k6/output"
	k6output "go.k6.io/k6/output"
)

const defaultSocketPath = "/tmp/k6.sock"

// SampleEnvelope is the JSON shape written to the socket for each k6 sample.
// Keeping it small makes the transport easy to inspect from any listener.
type SampleEnvelope struct {
	Metric    string            `json:"metric"`
	Value     float64           `json:"value"`
	Timestamp int64             `json:"timestamp"`
	Tags      map[string]string `json:"tags,omitempty"`
}

// Output is the output extension instance used by k6 during a test run.
type Output struct {
	socketPath string
	logger     logrus.FieldLogger

	conn    net.Conn
	writer  *bufio.Writer
	encoder *json.Encoder

	buffer  *k6output.SampleBuffer
	flusher *k6output.PeriodicFlusher
}

var _ output.Output = &Output{}

// init registers the output extension so k6 can load it from:
//
//	k6 run --out unixsock=/tmp/k6.sock script.js
func init() {
	output.RegisterExtension("unixsock", New)
}

// New is the constructor k6 calls when the output is selected.
// The ConfigArgument is the socket path passed after `--out unixsock=...`.
func New(params output.Params) (output.Output, error) {
	// Security note: this sample assumes the configured socket path comes from
	// trusted, pre-validated configuration. Production code should restrict
	// which local socket paths can be used before connecting.
	socketPath := params.ConfigArgument
	if socketPath == "" {
		socketPath = defaultSocketPath
	}

	logger := params.Logger
	if logger == nil {
		logger = logrus.New()
	}

	return &Output{
		socketPath: socketPath,
		logger:     logger,
	}, nil
}

func (o *Output) Description() string {
	return "Batches and sends k6 metric samples as JSON over a Unix domain socket."
}

// Start prepares the in-memory buffer, connects to the Unix socket, and starts
// a periodic flusher. AddMetricSamples() should stay non-blocking, so the real
// transport work happens asynchronously in flush().
func (o *Output) Start() error {
	o.buffer = new(k6output.SampleBuffer)

	conn, err := net.Dial("unix", o.socketPath)
	if err != nil {
		return fmt.Errorf("connect to unix socket %s: %w", o.socketPath, err)
	}

	o.conn = conn
	o.writer = bufio.NewWriterSize(conn, 64<<10)
	o.encoder = json.NewEncoder(o.writer)

	flusher, err := k6output.NewPeriodicFlusher(time.Second, o.flush)
	if err != nil {
		_ = o.conn.Close()
		o.conn = nil
		return fmt.Errorf("create periodic flusher: %w", err)
	}
	o.flusher = flusher

	return nil
}

// AddMetricSamples is called frequently by the k6 engine. The extension should
// avoid expensive work here, so it just appends samples to a thread-safe buffer.
func (o *Output) AddMetricSamples(samples []metrics.SampleContainer) {
	o.buffer.AddMetricSamples(samples)
}

// Stop asks the periodic flusher to do one final flush, then closes the socket.
func (o *Output) Stop() error {
	if o.flusher != nil {
		o.flusher.Stop()
	}

	if o.writer != nil {
		_ = o.writer.Flush()
	}

	if o.conn != nil {
		_ = o.conn.Close()
	}

	return nil
}

// flush drains the sample buffer, converts the k6-native samples into a simple
// JSON representation, and writes one JSON array per flush interval.
func (o *Output) flush() {
	buffered := o.buffer.GetBufferedSamples()
	if len(buffered) == 0 {
		return
	}

	payload := make([]SampleEnvelope, 0, countSamples(buffered))
	for _, container := range buffered {
		for _, sample := range container.GetSamples() {
			payload = append(payload, SampleEnvelope{
				Metric:    sample.Metric.Name,
				Value:     sample.Value,
				Timestamp: sample.Time.UnixMilli(),
				Tags:      sample.Tags.Map(),
			})
		}
	}

	if len(payload) == 0 {
		return
	}

	if err := o.encoder.Encode(payload); err != nil {
		o.logger.Errorf("unixsock output: encode metric batch: %v", err)
		return
	}

	if err := o.writer.Flush(); err != nil {
		o.logger.Errorf("unixsock output: flush metric batch: %v", err)
	}
}

func countSamples(buffered []metrics.SampleContainer) int {
	count := 0
	for _, container := range buffered {
		count += len(container.GetSamples())
	}
	return count
}
