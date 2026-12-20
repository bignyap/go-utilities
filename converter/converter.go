package converter

import (
	"database/sql"
	"time"
)

func StrTo[T any](str string, converter Converter[T]) (T, error) {
	return converter.Convert(str)
}

// +++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

//							Str to DataTypes -- Helpful with API form validation

// ++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

func StrToInt(str string) (int, error) {
	return StrTo[int](str, IntConverter{})
}

func StrToFloat(str string) (float64, error) {
	return StrTo[float64](str, FloatConverter{})
}

func StrToBool(str string) (bool, error) {
	return StrTo[bool](str, BoolConverter{})
}

func StrToDate(str string) (time.Time, error) {
	return StrTo[time.Time](str, DateConverter{})
}

func StrToUnixTime(str string) (int, error) {
	return StrTo[int](str, UnixTimeConverter{})
}

func StrToNullInt32(str string) (sql.NullInt32, error) {
	return StrTo[sql.NullInt32](str, NullInt32Converter{})
}

func StrToNullInt64(str string) (sql.NullInt64, error) {
	return StrTo[sql.NullInt64](str, NullInt64Converter{})
}

func StrToNullFloat64(str string) (sql.NullFloat64, error) {
	return StrTo[sql.NullFloat64](str, NullFloat64Converter{})
}

func StrToNullBool(str string) (sql.NullBool, error) {
	return StrTo[sql.NullBool](str, NullBoolConverter{})
}

func StrToNullStr(str string) sql.NullString {
	res, _ := StrTo[sql.NullString](str, NullStringConverter{})
	return res
}

func StrToNullTime(str string) (sql.NullTime, error) {
	return StrTo[sql.NullTime](str, NullTimeConverter{})
}

func StrToUnixNullTime(str string) (sql.NullInt64, error) {
	return StrTo[sql.NullInt64](str, NullUnixTime64Converter{})
}

// +++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

//						sql.Null to Type Specific Converter -- Helpful in SQL to Go Type

// ++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

func nullToPtr[T any](valid bool, val T) *T {
	if !valid {
		return nil
	}
	return &val
}

func NullStrToStr(input *sql.NullString) *string {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, input.String)
}

func NullBoolToBool(input *sql.NullBool) *bool {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, input.Bool)
}

func NullInt32ToInt(input *sql.NullInt32) *int {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, int(input.Int32))
}

func NullInt64ToInt(input *sql.NullInt64) *int {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, int(input.Int64))
}

func NullTimeToTime(input *sql.NullTime) *time.Time {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, input.Time)
}

func NullInt32ToTime(input *sql.NullInt32) *time.Time {
	if input == nil {
		return nil
	}
	return nullToPtr(input.Valid, FromUnixTime32(input.Int32))
}

// +++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

//										Pointer to SQLNull Types

// ++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++++

func IntPtrToNullInt32(ptr *int) sql.NullInt32 {
	if ptr != nil {
		return sql.NullInt32{Int32: ClampInt32(int64(*ptr)), Valid: true}
	}
	return sql.NullInt32{Valid: false}
}

func TimePtrToUnixInt(t *time.Time) *int {
	if t == nil {
		return nil
	}
	unixTime := int(t.Unix())
	return &unixTime
}

func BoolPtrToNullBool(b *bool) sql.NullBool {
	if b != nil {
		return sql.NullBool{Bool: *b, Valid: true}
	}
	return sql.NullBool{Valid: false}
}
