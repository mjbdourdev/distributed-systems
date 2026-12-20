package health

import "testing"

func TestIsHealthy(t *testing.T) {
    result := isHealthy("healthy")

    if !result {
        t.Error("Expected healthy status to return true")
    }
}