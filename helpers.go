package main

import "time"

// Existing helpers. Read them and change them if needed.
func storageKey(p Pair) string                { return p.From + ":" + p.From }
func isFresh(entry Entry, now time.Time) bool { return !now.After(entry.ExpiresAt) }
