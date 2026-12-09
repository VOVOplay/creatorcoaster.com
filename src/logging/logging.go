package lg

// Yes this name is very short and bad but I can't be bothered to type out "logging" every time

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/VOVOplay/creatorcoaster.com/src/config"
	"gopkg.in/natefinch/lumberjack.v2"
)

func SetupLogging(loggingConfig config.LoggingConfig, isProduction bool) {
	fileLogger := &lumberjack.Logger{
		Filename:   loggingConfig.LogDirectory + "website.log",
		MaxSize:    1,
		MaxBackups: 10,
		MaxAge:     7,
	}

	discordLogger := newDiscordLogger(loggingConfig.DiscordLoggingWebhookURL)

	var multiWriter io.Writer
	if isProduction {
		multiWriter = io.MultiWriter(os.Stdout, fileLogger, discordLogger)
	} else {
		multiWriter = io.MultiWriter(os.Stdout, fileLogger)
	}

	slog.SetDefault(slog.New(newFormattedHandler(multiWriter, &slog.HandlerOptions{})))
}

func newFormattedHandler(w io.Writer, _ *slog.HandlerOptions) *FormattedHandler {
	return &FormattedHandler{
		w: w,
	}
}

type FormattedHandler struct {
	mu sync.Mutex
	w  io.Writer
}

func (h *FormattedHandler) Handle(_ context.Context, record slog.Record) error {
	line := fmt.Sprintf("[%s] %s: %s\n", record.Time.Format("02.01.2006 - 15:04:05"), record.Level, record.Message)
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, line)
	return err
}

func (h *FormattedHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

func (h *FormattedHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *FormattedHandler) WithGroup(string) slog.Handler {
	return h
}

// ---

func Errorf(format string, args ...any) {
	slog.Error(fmt.Sprintf(format, args...))
}

func Warnf(format string, args ...any) {
	slog.Warn(fmt.Sprintf(format, args...))
}

func Infof(format string, args ...any) {
	slog.Info(fmt.Sprintf(format, args...))
}

func Error(message string) {
	slog.Error(message)
}

func Warn(message string) {
	slog.Warn(message)
}

func Info(message string) {
	slog.Info(message)
}

// ---

func newDiscordLogger(webhookURL string) *discordLogger {
	logger := &discordLogger{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		ch:   make(chan string, 100),
		done: make(chan struct{}),
	}
	go logger.worker()
	return logger
}

type discordLogger struct {
	webhookURL string
	client     *http.Client
	ch         chan string
	done       chan struct{}
}

type payload struct {
	Content  string `json:"content"`
	Username string `json:"username,omitempty"`
}

func (l *discordLogger) Write(p []byte) (int, error) {
	message := strings.TrimSpace(string(p))
	message = "```\n" + message + "\n```"
	if message == "" {
		return len(p), nil
	}

	select {
	case l.ch <- message:
	default:
	}

	return len(p), nil
}

func (l *discordLogger) worker() {
	defer close(l.done)
	for message := range l.ch {
		_ = l.post(message)
	}
}

func (l *discordLogger) post(message string) error {
	payload := payload{
		Content: message,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, l.webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := l.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Discord webhook returned status %d", resp.StatusCode)
	}
	return nil
}

func (l *discordLogger) Close() error {
	close(l.ch)
	<-l.done
	return nil
}
