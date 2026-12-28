package audit

import "strings"

const RedactedValue = "[REDACTED]"

var sensitiveKeys = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"api_key",
	"apikey",
	"authorization",
	"credential",
	"private_key",
	"privatekey",
	"access_key",
	"accesskey",
	"client_secret",
	"ciphertext",
	"encrypted_key",
	"identity_key",
	"prekey",
	"one_time_key",
	"session_key",
	"ssn",
	"credit_card",
	"card_number",
	"cvv",
	"pin",
}

// IsSensitiveKey returns true if key matches a known secret, credential, crypto, or PII field name.
func IsSensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, needle := range sensitiveKeys {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

// RedactMap returns a sanitized deep copy of in with all sensitive keys replaced by RedactedValue.
func RedactMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		if IsSensitiveKey(k) {
			out[k] = RedactedValue
			continue
		}
		out[k] = RedactValue(v)
	}
	return out
}

// RedactValue recursively redacts nested maps and slices.
func RedactValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return RedactMap(val)
	case []any:
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = RedactValue(item)
		}
		return out
	default:
		return v
	}
}
