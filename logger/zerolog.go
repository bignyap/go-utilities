package logger

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"
)

// Zerologger implements the Logger interface using zerolog.
type Zerologger struct {
	log       zerolog.Logger
	component string
	fields    []Field
}

// NewZerologger creates a new zerolog-based logger.
func NewZerologger(cfg LogConfig) (*Zerologger, error) {
	level := parseLevel(cfg.Level)
	zerolog.SetGlobalLevel(level)

	writers, err := setupWriters(cfg)
	if err != nil {
		return nil, err
	}

	var writer io.Writer
	if len(writers) == 1 {
		writer = writers[0]
	} else {
		writer = io.MultiWriter(writers...)
	}

	var zlog zerolog.Logger
	if cfg.Format == "pretty" && cfg.Environment == "dev" {
		consoleWriter := zerolog.ConsoleWriter{Out: writer, TimeFormat: "15:04:05"}
		zlog = zerolog.New(consoleWriter).With().Timestamp().Logger()
	} else {
		zlog = zerolog.New(writer).With().Timestamp().Logger()
	}

	for k, v := range cfg.Fields {
		zlog = zlog.With().Interface(k, v).Logger()
	}

	return &Zerologger{log: zlog}, nil
}

func (l *Zerologger) Debug(ctx context.Context, msg string, fields ...Field) {
	event := l.log.Debug()
	l.addContextFields(ctx, event)
	l.addFields(event, fields)
	event.Msg(msg)
}

func (l *Zerologger) Info(ctx context.Context, msg string, fields ...Field) {
	event := l.log.Info()
	l.addContextFields(ctx, event)
	l.addFields(event, fields)
	event.Msg(msg)
}

func (l *Zerologger) Warn(ctx context.Context, msg string, fields ...Field) {
	event := l.log.Warn()
	l.addContextFields(ctx, event)
	l.addFields(event, fields)
	event.Msg(msg)
}

func (l *Zerologger) Error(ctx context.Context, msg string, err error, fields ...Field) {
	event := l.log.Error()
	l.addContextFields(ctx, event)
	if err != nil {
		event = event.Err(err)
	}
	l.addFields(event, fields)
	event.Msg(msg)
}

func (l *Zerologger) Fatal(ctx context.Context, msg string, err error, fields ...Field) {
	event := l.log.Fatal()
	l.addContextFields(ctx, event)
	if err != nil {
		event = event.Err(err)
	}
	l.addFields(event, fields)
	event.Msg(msg)
}

func (l *Zerologger) WithTraceID(traceID string) Logger {
	if traceID == "" {
		return l
	}
	newLog := l.log.With().Str("trace_id", traceID).Logger()
	return l.cloneWith(newLog)
}

func (l *Zerologger) WithFields(fields ...Field) Logger {
	if len(fields) == 0 {
		return l
	}
	ctx := l.log.With()
	for _, f := range fields {
		ctx = ctx.Interface(f.Key, f.Value)
	}
	newLog := ctx.Logger()
	newFields := append(l.fields, fields...)
	return &Zerologger{log: newLog, component: l.component, fields: newFields}
}

func (l *Zerologger) WithComponent(component string) Logger {
	if component == "" {
		return l
	}
	newLog := l.log.With().Str("component", component).Logger()
	return &Zerologger{log: newLog, component: component, fields: l.fields}
}

func (l *Zerologger) ToContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx = context.WithValue(ctx, LoggerContextKey, l)
	if l.component != "" {
		ctx = context.WithValue(ctx, ComponentKey, l.component)
	}
	return ctx
}

func (l *Zerologger) AddField(key string, value interface{}) Logger {
	newLog := l.log.With().Interface(key, value).Logger()
	newFields := append(l.fields, Field{Key: key, Value: value})
	return &Zerologger{log: newLog, component: l.component, fields: newFields}
}

func (l *Zerologger) addContextFields(ctx context.Context, event *zerolog.Event) {
	if ctx == nil {
		return
	}
	if traceID := GetTraceIDFromContext(ctx); traceID != "" {
		event.Str("trace_id", traceID)
	}
}

func (l *Zerologger) addFields(event *zerolog.Event, fields []Field) {
	if l.component != "" {
		event.Str("component", l.component)
	}
	for _, f := range fields {
		event.Interface(f.Key, f.Value)
	}
}

func (l *Zerologger) cloneWith(newLog zerolog.Logger) *Zerologger {
	return &Zerologger{log: newLog, component: l.component, fields: l.fields}
}

func parseLevel(level string) zerolog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	case "none", "off", "silent":
		return zerolog.Disabled
	default:
		return zerolog.InfoLevel
	}
}

func setupWriters(cfg LogConfig) ([]io.Writer, error) {
	var writers []io.Writer
	switch cfg.Output {
	case "stdout":
		writers = append(writers, os.Stdout)
	case "file":
		// TODO: Implement file writer with rotation
	case "both":
		writers = append(writers, os.Stdout)
		// TODO: Add file writer here
	default:
		writers = append(writers, os.Stdout)
	}
	return writers, nil
}

// MemoryWriter is useful for testing.
type MemoryWriter struct {
	Buffer *bytes.Buffer
}

func (m *MemoryWriter) Write(p []byte) (int, error) {
	return m.Buffer.Write(p)
}
