package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/bignyap/go-utilities/converter"
)

func main() {
	n, err := converter.StrToInt("42")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("StrToInt:", n)

	nullStr := sql.NullString{String: "hello", Valid: true}
	fmt.Println("NullStrToStr:", *converter.NullStrToStr(&nullStr))

	pgText := converter.ToPgText(converter.NullStrToStr(&nullStr))
	fmt.Println("ToPgText:", pgText.String, "valid:", pgText.Valid)
}
