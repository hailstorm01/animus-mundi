// Package cardtests holds the card tests (TestCard_*): one file per card or
// group, written from the cards' rules text on the public API, Fixture and
// enginetest. It has test files only, besides this one. A card test that must
// call an unexported kernel declaration stays in pkg/engine as a white-box test
// (ADR 0011).
package cardtests
