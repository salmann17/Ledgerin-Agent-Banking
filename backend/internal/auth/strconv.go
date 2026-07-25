package auth

import "strconv"

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

func atoi(v string) (int64, error) { return strconv.ParseInt(v, 10, 64) }
