package converter

import (
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ClampInt32 converts an int64 to int32, clamping to [math.MinInt32, math.MaxInt32].
func ClampInt32(v int64) int32 {
	if v > math.MaxInt32 {
		return math.MaxInt32
	}
	if v < math.MinInt32 {
		return math.MinInt32
	}
	return int32(v)
}

// SafeInt32 converts an int to int32, clamping to [math.MinInt32, math.MaxInt32].
func SafeInt32(v int) int32 {
	return ClampInt32(int64(v))
}

// SafeInt32Ptr safely converts an *int to *int32 (returning nil for nil input).
func SafeInt32Ptr(v *int) *int32 {
	if v == nil {
		return nil
	}
	out := SafeInt32(*v)
	return &out
}

func ToPgInt4(ptr *int) pgtype.Int4 {
	if ptr == nil {
		return pgtype.Int4{Valid: false}
	}
	return pgtype.Int4{Int32: ClampInt32(int64(*ptr)), Valid: true}
}

func ToPgInt4FromTime(t time.Time) pgtype.Int4 {
	return pgtype.Int4{Int32: ClampInt32(t.Unix()), Valid: true}
}

func ToPgInt4FromTimePtr(ptr *time.Time) pgtype.Int4 {
	if ptr == nil {
		return pgtype.Int4{Valid: false}
	}
	return ToPgInt4FromTime(*ptr)
}

func ToPgText(ptr *string) pgtype.Text {
	if ptr == nil {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *ptr, Valid: true}
}

func ToPgBool(ptr *bool) pgtype.Bool {
	if ptr == nil {
		return pgtype.Bool{Valid: false}
	}
	return pgtype.Bool{Bool: *ptr, Valid: true}
}

func FromPgInt4Ptr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	val := int(v.Int32)
	return &val
}

func FromPgInt4TimePtr(v pgtype.Int4) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.Unix(int64(v.Int32), 0)
	return &t
}

func FromPgText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	return &v.String
}

func FromPgBool(v pgtype.Bool) *bool {
	if !v.Valid {
		return nil
	}
	return &v.Bool
}

func ToPgInt4FromTimeOrDate(t *TimeOrDate) pgtype.Int4 {
	if t == nil {
		return pgtype.Int4{Valid: false}
	}
	return pgtype.Int4{
		Int32: ClampInt32(t.Unix()),
		Valid: true,
	}
}

func ToTimeOrDatePtr(t *time.Time) *TimeOrDate {
	if t == nil {
		return nil
	}
	return &TimeOrDate{Time: *t}
}
