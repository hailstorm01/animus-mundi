// Package enginetest is the scenario harness for the engine's tests: the Scene
// (a match with its setup handle and scripted choosers), the card builders, the
// loader for real cards from data/cards, the scripted chooser, the Recorder, and
// the helpers that more than one test file uses. It is setup only: it opens
// the engine's setup handle (engine.Fixture) and applies actions through the
// engine's public API, and it asserts nothing about rules. It names no card (the
// card-name fence of cardtown lint fences covers it).
//
// It is test support, like net/http/httptest: pkg/engine's tests import it, and
// no production code does. Helpers that call unexported kernel code are not
// here but in pkg/engine's harness_whitebox_test.go (ADR 0011).
package enginetest
