package langserver

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// Duration time.Duration wrapper
type Duration time.Duration

// MarshalJSON method  mash to json
func (d Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(d).String())
}

// UnmarshalJSON method Unmash duration from string or decimal
func (d *Duration) UnmarshalJSON(b []byte) error {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	switch value := v.(type) {
	case float64:
		*d = Duration(time.Duration(value))
		return nil
	case string:
		tmp, err := time.ParseDuration(value)
		if err != nil {
			return err
		}
		*d = Duration(tmp)
		return nil
	default:
		return errors.New("invalid duration")
	}
}

// UnmarshalYAML method Unmash duration from string or decimal
func (d *Duration) UnmarshalYAML(unmarshal func(any) error) error {
	var v any
	if err := unmarshal(&v); err != nil {
		return err
	}
	switch value := v.(type) {
	case string:
		// Plain integers are nanoseconds, matching the JSON path;
		// otherwise Go duration syntax ("1s", "200ms", ...).
		if dur, err := time.ParseDuration(value); err == nil {
			*d = Duration(dur)
			return nil
		}
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		*d = Duration(time.Duration(n))
		return nil
	case int:
		*d = Duration(time.Duration(value))
		return nil
	case int64:
		*d = Duration(time.Duration(value))
		return nil
	case uint64:
		*d = Duration(time.Duration(value))
		return nil
	case float64:
		*d = Duration(time.Duration(value))
		return nil
	default:
		return errors.New("invalid duration")
	}
}
