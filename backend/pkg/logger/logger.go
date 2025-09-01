package logger

import (
	"io"
	"os"
	"path/filepath"
	"plenut-backend/pkg/configs"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var logger *lumberjack.Logger

func SetupLogger(logConf *configs.LogConfig) {
	logger := &lumberjack.Logger{
		Filename:   filepath.Join(logConf.LogSavePath, logConf.LogFileName),
		MaxSize:    logConf.MaxSize,
		MaxBackups: logConf.MaxBackups,
		MaxAge:     3,
		Compress:   logConf.Compress,
	}

	lvl, err := log.ParseLevel(logConf.Level)
	if err != nil {
		log.SetLevel(lvl)
	} else {
		log.SetLevel(log.InfoLevel)
	}

	mw := io.MultiWriter(os.Stdout, logger)
	log.SetOutput(mw)

	log.SetFormatter(&log.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})
}

func Close() {
	logger.Close()
}

func WithTrace(c *gin.Context) *log.Entry {
	fields := log.Fields{}

	if len(c.GetString("X-Trace-ID")) > 0 {
		fields["trace_id"] = c.GetString("X-Trace-ID")
	}
	if len(c.GetString("X-Span-ID")) > 0 {
		fields["span_id"] = c.GetString("X-Span-ID")
	}

	return log.WithFields(fields)
}
