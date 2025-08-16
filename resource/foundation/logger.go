package foundation

import (
	"context"
	"fmt"
	"foundation/botutil"
	"foundation/config"
	"gitlab.com/am0314/gfig"
	"log/slog"
)

var (
	LogCore           = LogV1{}
	Logger    ILogger = LogCore
	BotLogger LogV2
)

type ILogger interface {
	Debug(format string, a ...any)
	Info(format string, a ...any)
	Warn(format string, a ...any)
	Error(format string, a ...any)
	Panic(format string, a ...any)
	Fatal(format string, a ...any)
}

type logConfig struct {
	LogLevel string `gfig:"LOG_LEVEL"`
}

type LogV1 struct{}

type LogV2 struct {
	Bot              *botutil.TGNotify
	NotifyLevelLimit slog.Level // 僅通知這個level以上的
	Mode             string
	Service          string
}

func LogInit(comparable map[string]string) {
	conf, err := gfig.ConfigInitExport(logConfig{})
	if err != nil {
		panic(err)
	}

	switch conf.LogLevel {
	case "debug":
		LogCore.SetLogLoggerLevel(slog.LevelDebug)
	case "info":
		LogCore.SetLogLoggerLevel(slog.LevelInfo)
	case "warn":
		LogCore.SetLogLoggerLevel(slog.LevelWarn)
	case "error":
		LogCore.SetLogLoggerLevel(slog.LevelError)
	default:
		LogCore.SetLogLoggerLevel(slog.LevelInfo)
	}
}

func GetLogger() ILogger {
	return Logger
}
func SetLogger(setLogger ILogger) {
	Logger = setLogger
}

func (l LogV1) Debug(format string, a ...any) {
	slog.Debug(format, a...)
}

// Error implements akaseea.ILogger.
func (l LogV1) Error(format string, a ...any) {
	slog.Error(format, a...)
}

// Fatal implements akaseea.ILogger.
func (l LogV1) Fatal(format string, a ...any) {
	slog.Error(format, a...)
}

// Info implements akaseea.ILogger.
func (l LogV1) Info(format string, a ...any) {
	slog.Info(format, a...)
}

// Warn implements akaseea.ILogger.
func (l LogV1) Warn(format string, a ...any) {
	slog.Warn(format, a...)
}

// Panic implements akaseea.ILogger.
func (l LogV1) Panic(format string, a ...any) {
	slog.Error(format, a...)
	panic(format)
}
func (l LogV1) ErrorContext(c context.Context, msg string, arg ...interface{}) {
	slog.ErrorContext(c, msg, arg...)
}
func (l LogV1) InfoContext(c context.Context, msg string, arg ...interface{}) {
	slog.InfoContext(c, msg, arg...)
}
func (l LogV1) WarnContext(c context.Context, msg string, arg ...interface{}) {
	slog.WarnContext(c, msg, arg...)
}
func (l LogV1) SetLogLoggerLevel(logLevel slog.Level) {
	slog.SetLogLoggerLevel(logLevel)
}

func Fatal(format string, a ...any) {
	Logger.Fatal(format, a...)
}
func Info(format string, a ...any) {
	Logger.Info(format, a...)
}
func Panic(format string, a ...any) {
	Logger.Panic(format, a...)
}
func Warn(format string, a ...any) {
	Logger.Warn(format, a...)
}
func Error(format string, a ...any) {
	Logger.Error(format, a...)
}
func Debug(format string, a ...any) {
	Logger.Debug(format, a...)
}

func LogV2Init(mode, service string) {
	BotLogger = LogV2{
		Bot:              botutil.CsSkinTGBot,
		NotifyLevelLimit: slog.LevelError,
		Mode:             mode,
		Service:          service,
	}
}

func (l LogV2) Debug(format string, a ...any) {
	l.logAndNotify(slog.LevelDebug, "DEBUG", format, a...)
}
func (l LogV2) Error(format string, a ...any) {
	l.logAndNotify(slog.LevelError, "ERROR", format, a...)
}
func (l LogV2) Fatal(format string, a ...any) {
	l.logAndNotify(slog.LevelError, "FATAL", format, a...)
}
func (l LogV2) Info(format string, a ...any) {
	l.logAndNotify(slog.LevelInfo, "INFO", format, a...)
}
func (l LogV2) Warn(format string, a ...any) {
	l.logAndNotify(slog.LevelWarn, "ERROR", format, a...)
}
func (l LogV2) Panic(format string, a ...any) {
	l.logAndNotify(slog.LevelWarn, "PANIC", format, a...)
}
func (l LogV2) logAndNotify(level slog.Level, tag, format string, a ...any) {
	slog.Log(context.Background(), level, format, a...)
	msg := fmt.Sprintf("%s-%s [%s] %s %s", l.Mode, l.Service, tag, format, a)

	if level < l.NotifyLevelLimit {
		return
	}

	if l.Mode == config.DEV || l.Mode == config.UAT {
		Error("mode in dev and uat don't notify msg: ", msg)
		return
	}

	go func() {
		if err := l.Bot.SendMessage(msg); err != nil {
			Error("failed to send Telegram alert err", err)
		}
	}()
}
