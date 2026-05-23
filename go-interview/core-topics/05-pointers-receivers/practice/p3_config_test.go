package practice

import "testing"

func TestConfig(t *testing.T) {
	c := NewConfig()
	if c == nil {
		t.Fatal("NewConfig() returned nil")
	}

	c.Set("host", "localhost")
	c.Set("port", "8080")

	if got := c.Get("host"); got != "localhost" {
		t.Errorf("Get(host) = %q, want %q", got, "localhost")
	}
	if got := c.Get("port"); got != "8080" {
		t.Errorf("Get(port) = %q, want %q", got, "8080")
	}
	if got := c.Get("missing"); got != "" {
		t.Errorf("Get(missing) = %q, want %q", got, "")
	}
}
