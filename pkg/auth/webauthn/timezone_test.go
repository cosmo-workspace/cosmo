package webauthn_test

import "time"

func init() {
	// Expected values and snapshots are written in JST, so fix the local time zone
	// to make the tests independent of the environment (e.g. UTC on CI).
	time.Local = time.FixedZone("JST", 9*60*60)
}
