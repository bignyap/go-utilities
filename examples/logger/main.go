package main

import (
	"context"
	"fmt"

	"github.com/bignyap/go-utilities/logger"
)

func main() {

	fmt.Println("Welcome to debugging")

	log := logger.GetGlobalLogger()

	log.Info(context.Background(), "Calling some function",
		logger.Field{
			Key:   "function",
			Value: "SomeFunction",
		},
	)
}
