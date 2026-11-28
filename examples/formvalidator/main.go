package main

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/bignyap/go-utilities/formvalidator"
)

func main() {
	form := url.Values{
		"page": {"2"},
		"name": {"alice"},
	}
	req, _ := http.NewRequest(http.MethodPost, "/items", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if err := formvalidator.ParseFormData(req); err != nil {
		log.Fatal(err)
	}

	ints, err := formvalidator.ParseIntFromForm(req, []string{"page"})
	if err != nil {
		log.Fatal(err)
	}
	strs, err := formvalidator.ParseStringFromForm(req, []string{"name"})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("page=%d name=%s\n", ints["page"], strs["name"])
}
