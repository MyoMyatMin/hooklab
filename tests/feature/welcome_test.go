package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheHookLabPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("HookLab")
}
