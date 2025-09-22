package logging

import (
	"os"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLogger(t *testing.T) {
	logger := logrus.New()
	logger.Println("Hello World!")
}

func TestLevel(t *testing.T) {
	logger := logrus.New()
	// default logger levelnya adalah info sehingga level dibawahnya tidak akan tampil
	logger.SetLevel(logrus.TraceLevel) // berfungsi untuk menentukan minimum logger level

	logger.Trace("Log")
	logger.Debug("Log")
	logger.Info("Log")
	logger.Warn("Log")
	logger.Error("Log")
	logger.Fatal("Log")
}

func TestOutput(t *testing.T) {
	logger := logrus.New()

	file, _ := os.OpenFile("application.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	logger.SetOutput(file)

	logger.Info("Log")
	logger.Warn("Log")
	logger.Error("Log")

}

func TestJSONFormatter(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})

	logger.Info("Log")
	logger.Warn("Log")
	logger.Error("Log")

}

func TestField(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{})
	logger.Info("Hello World")

	var fields logrus.Fields = logrus.Fields{
		"username": "anya",
		"age":      "5",
	}
	// logger.WithField("username", "anya").Info("Hello World")
	// logger.WithField("username", "anya").WithField("age", "5").Info("Hello World")
	logger.WithFields(fields).Info("Hello World")
}

func TestEntry(t *testing.T) {
	logger := logrus.New() // logger itu membuat entry sementara yang bisa digunakan dengan field
	logger.SetFormatter(&logrus.JSONFormatter{})

	entry := logrus.NewEntry(logger) // entry itu enaknya bisa simpan data, seperti field untuk digunakan terus menerus
	entry = entry.WithField("username", "anya")
	// entry.WithField itu membuat entry baru dengan field tersebut, bukan menkonfigurasi entry yang sudah ada dengan field tersebut
	entry.Info("Hello World!")
}
