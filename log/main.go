package main

import "github.com/sirupsen/logrus"

func main() {
	log := logrus.New()
	log.SetLevel(logrus.InfoLevel)
	log.Info("This is an info message")
	log.Warn("This is a warning message")
}
