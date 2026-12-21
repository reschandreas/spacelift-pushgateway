package helper

import (
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestLoggerInit(t *testing.T) {
	LoggerInit()

	formatter, ok := log.StandardLogger().Formatter.(*log.JSONFormatter)
	assert.True(t, ok, "expected JSON formatter")
	if ok {
		assert.Equal(t, "message", formatter.FieldMap[log.FieldKeyMsg])
		assert.Equal(t, "timestamp", formatter.FieldMap[log.FieldKeyTime])
	}
}
