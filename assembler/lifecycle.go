package assembler

import (
	"time"
	"example.com/go60/manifest"
)

func Expire(store *manifest.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
