package formvalidator

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"github.com/bignyap/go-utilities/converter"
)

func ParseFormData(r *http.Request) error {
	if err := r.ParseForm(); err != nil {
		return fmt.Errorf("error parsing form data: %w", err)
	}
	return nil
}

func ParseFromForm[T any](r *http.Request, fields []string, conv converter.Converter[T]) (map[string]T, error) {
	result := make(map[string]T, len(fields))
	for _, field := range fields {
		val, err := conv.Convert(r.FormValue(field))
		if err != nil {
			return nil, err
		}
		result[field] = val
	}
	return result, nil
}

func ParseStringFromForm(r *http.Request, fields []string) (map[string]string, error) {
	parsed := make(map[string]string, len(fields))
	for _, field := range fields {
		val := r.FormValue(field)
		if val == "" {
			return nil, fmt.Errorf("%s parameter needs to be a valid string", field)
		}
		parsed[field] = val
	}
	return parsed, nil
}

func ParseIntFromForm(r *http.Request, fields []string) (map[string]int, error) {
	return ParseFromForm(r, fields, converter.IntConverter{})
}

func ParseFloatFromForm(r *http.Request, fields []string) (map[string]float64, error) {
	return ParseFromForm(r, fields, converter.FloatConverter{})
}

func ParseBoolFromForm(r *http.Request, fields []string) (map[string]bool, error) {
	return ParseFromForm(r, fields, converter.BoolConverter{})
}

func ParseDateFormForm(r *http.Request, fields []string) (map[string]time.Time, error) {
	return ParseFromForm(r, fields, converter.DateConverter{})
}

func ParseUnixTimeFromForm(r *http.Request, fields []string) (map[string]int, error) {
	return ParseFromForm(r, fields, converter.UnixTimeConverter{})
}

func ParseNullInt32FromForm(r *http.Request, fields []string) (map[string]sql.NullInt32, error) {
	return ParseFromForm(r, fields, converter.NullInt32Converter{})
}

func ParseNullInt64FromForm(r *http.Request, fields []string) (map[string]sql.NullInt64, error) {
	return ParseFromForm(r, fields, converter.NullInt64Converter{})
}

func ParseNullFloat64FromForm(r *http.Request, fields []string) (map[string]sql.NullFloat64, error) {
	return ParseFromForm(r, fields, converter.NullFloat64Converter{})
}

func ParseNullBoolFromForm(r *http.Request, fields []string) (map[string]sql.NullBool, error) {
	return ParseFromForm(r, fields, converter.NullBoolConverter{})
}

func ParseNullStringFromForm(r *http.Request, fields []string) (map[string]sql.NullString, error) {
	return ParseFromForm(r, fields, converter.NullStringConverter{})
}

func ParseNullTimeFromForm(r *http.Request, fields []string) (map[string]sql.NullTime, error) {
	return ParseFromForm(r, fields, converter.NullTimeConverter{})
}

func ParseNullUnixTimeFromForm(r *http.Request, fields []string) (map[string]sql.NullInt64, error) {
	return ParseFromForm(r, fields, converter.NullUnixTime64Converter{})
}

func ParseNullUnixTime32FromForm(r *http.Request, fields []string) (map[string]sql.NullInt32, error) {
	parsed, err := ParseFromForm(r, fields, converter.NullUnixTime64Converter{})
	if err != nil {
		return nil, err
	}

	result := make(map[string]sql.NullInt32, len(parsed))
	for k, v := range parsed {
		if !v.Valid {
			result[k] = sql.NullInt32{Valid: false}
		} else {
			result[k] = sql.NullInt32{Int32: converter.ClampInt32(v.Int64), Valid: true}
		}
	}
	return result, nil
}
