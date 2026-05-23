package practice

// P3. Immutable vs mutable receivers
//
// Implement a Config struct backed by a map[string]string.
//
//   Get(key string) string      — value receiver, read-only
//   Set(key, val string)        — pointer receiver, mutates state
//
// The design choice: Get doesn't need to mutate, but Set does.
// Using a value receiver on Set would silently drop the change.

type Config struct {
	// TODO: add fields
}

func NewConfig() *Config {
	// TODO: return an initialised Config
	return nil
}

func (c Config) Get(key string) string {
	// TODO: implement
	return ""
}

func (c *Config) Set(key, val string) {
	// TODO: implement
}
