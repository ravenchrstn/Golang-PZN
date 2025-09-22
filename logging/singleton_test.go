package logging

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestSingleton(t *testing.T) {
	logrus.Info("Hello World")
	logrus.Error("Hello World")

	logrus.SetFormatter(&logrus.JSONFormatter{})
	// logger := logrus.New()
	// logger di sini adalah TextFormatter
	logrus.Info("Hello World")
	logrus.Error("Hello World")
}
