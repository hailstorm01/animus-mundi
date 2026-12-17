// Package enginetest is the scenario harness for the engine's tests: the Scene
// (a match with its setup handle and scripted choosers), the card builders, the
// loader for real cards from data/cards, the scripted chooser, the Recorder, and
// the helpers that more than one test file uses. It holds setup, which opens the
// engine's setup handle (engine.Fixture) and applies actions through the
// engine's public API, and the assertion helpers that test files share (Want...).
// The FR ID a test pins is in the test's name. It names no card (the card-name
// fence of cardtown lint fences covers it), and a helper that only card tests
// use is not here but in cardtests/helpers_test.go (ADR 0011).
//
// It is test support, like net/http/httptest: pkg/engine's tests import it, and
// no production code does. Helpers that call unexported kernel code are not
// here but in pkg/engine's harness_whitebox_test.go (ADR 0011).
package enginetest
