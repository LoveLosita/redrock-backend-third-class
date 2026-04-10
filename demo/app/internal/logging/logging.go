package logging

import (
	"context"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel/trace"
)

// NewLogger 返回一个足够清晰的文本日志器。
// 课堂里我们更关心“日志里有什么字段”，而不是把日志系统做得多复杂。
func NewLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

// TraceIDFromContext 用来把 trace_id 从 context 里取出来。
// 这能帮助学生理解：日志和 trace 不是两条完全分离的线，它们可以互相串起来。
func TraceIDFromContext(ctx context.Context) string {
	spanContext := trace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return ""
	}

	return spanContext.TraceID().String()
}
