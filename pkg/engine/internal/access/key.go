// Package access holds Key, the one value that opens Game.Fixture. Because the
// package sits under pkg/engine/internal, only packages under pkg/engine/ can
// import it, so only they can build a Key and set a match up without the
// rules. Nothing else belongs here (ADR 0011).
package access

// Key opens Game.Fixture. Its field is unexported and the package is internal
// to pkg/engine, so code outside pkg/engine cannot name or build one.
type Key struct{ private struct{} }
