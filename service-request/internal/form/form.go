// Package form describes the dynamic form of a service type and checks submitted data against it.
package form

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"service-request/internal/apperr"
)

const (
	TypeText     = "text"
	TypeTextarea = "textarea"
	TypeNumber   = "number"
	TypeDate     = "date"
	TypeSelect   = "select"
	TypeBoolean  = "boolean"

	maxFields     = 50
	maxTextLength = 5000
)

var keyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{0,49}$`)

type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}

// ValidateFields checks a form definition and trims its texts.
func ValidateFields(fields []Field) ([]Field, error) {
	if len(fields) > maxFields {
		return nil, apperr.Invalid("Biểu mẫu có tối đa %d trường", maxFields)
	}
	out := make([]Field, 0, len(fields))
	seen := map[string]bool{}
	for i, f := range fields {
		f.Label = strings.TrimSpace(f.Label)
		if !keyPattern.MatchString(f.Key) {
			return nil, apperr.Invalid("Trường %d: khoá %q không hợp lệ (chữ, số, gạch dưới, bắt đầu bằng chữ)", i+1, f.Key)
		}
		if seen[f.Key] {
			return nil, apperr.Invalid("Khoá %q bị trùng", f.Key)
		}
		seen[f.Key] = true
		if f.Label == "" {
			return nil, apperr.Invalid("Trường %q thiếu nhãn", f.Key)
		}
		switch f.Type {
		case TypeText, TypeTextarea, TypeNumber, TypeDate, TypeBoolean:
			f.Options = nil
		case TypeSelect:
			options := make([]string, 0, len(f.Options))
			for _, o := range f.Options {
				if o = strings.TrimSpace(o); o != "" && !slices.Contains(options, o) {
					options = append(options, o)
				}
			}
			if len(options) == 0 {
				return nil, apperr.Invalid("Trường %q cần ít nhất một lựa chọn", f.Label)
			}
			f.Options = options
		default:
			return nil, apperr.Invalid("Trường %q có kiểu %q không được hỗ trợ", f.Label, f.Type)
		}
		out = append(out, f)
	}
	return out, nil
}

// Clean checks data against the fields and returns it without empty values.
// A draft may leave required fields out; final data may not.
func Clean(fields []Field, data map[string]any, final bool) (map[string]any, error) {
	out := make(map[string]any, len(data))
	known := make(map[string]bool, len(fields))
	for _, f := range fields {
		known[f.Key] = true
		value, err := cleanValue(f, data[f.Key])
		if err != nil {
			return nil, err
		}
		if value == nil {
			if final && f.Required {
				return nil, apperr.Invalid("%s là bắt buộc", f.Label)
			}
			continue
		}
		out[f.Key] = value
	}
	for key := range data {
		if !known[key] {
			return nil, apperr.Invalid("Trường %q không có trong biểu mẫu", key)
		}
	}
	return out, nil
}

// cleanValue returns nil for an empty value.
func cleanValue(f Field, raw any) (any, error) {
	if raw == nil {
		return nil, nil
	}
	switch f.Type {
	case TypeNumber:
		if n, ok := raw.(float64); ok {
			return n, nil
		}
		if s, ok := raw.(string); ok && strings.TrimSpace(s) == "" {
			return nil, nil
		}
		return nil, apperr.Invalid("%s phải là số", f.Label)
	case TypeBoolean:
		if b, ok := raw.(bool); ok {
			return b, nil
		}
		return nil, apperr.Invalid("%s phải là đúng hoặc sai", f.Label)
	}

	s, ok := raw.(string)
	if !ok {
		return nil, apperr.Invalid("%s phải là chuỗi", f.Label)
	}
	if s = strings.TrimSpace(s); s == "" {
		return nil, nil
	}
	switch f.Type {
	case TypeDate:
		if _, err := time.Parse(time.DateOnly, s); err != nil {
			return nil, apperr.Invalid("%s phải là ngày dạng YYYY-MM-DD", f.Label)
		}
	case TypeSelect:
		if !slices.Contains(f.Options, s) {
			return nil, apperr.Invalid("%s có giá trị ngoài danh sách", f.Label)
		}
	default:
		if utf8.RuneCountInString(s) > maxTextLength {
			return nil, apperr.Invalid("%s dài tối đa %d ký tự", f.Label, maxTextLength)
		}
	}
	return s, nil
}
