package library

import "context"

// Setting returns a stored value, or "" if key was never set.
func (l *Library) Setting(key string) (string, error) {
	values, err := query(l, func(r row) string { return r.text(0) }, "SELECT value FROM settings WHERE key = ?", key)
	if err != nil || len(values) == 0 {
		return "", err
	}
	return values[0], nil
}

// SetSetting stores a value under key.
func (l *Library) SetSetting(key, value string) error {
	_, err := l.db.Execute(context.Background(),
		"INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value", key, value)
	return err
}
