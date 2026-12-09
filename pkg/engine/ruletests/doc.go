// Package ruletests holds the rule scenario tests (TestFR_*, and the other
// tests that aren't card tests), written from FRD 01 on the public API,
// Fixture and enginetest. It has test files only, besides this one. A rule test
// that must call an unexported kernel declaration stays in pkg/engine as a
// white-box test (ADR 0011).
package ruletests
