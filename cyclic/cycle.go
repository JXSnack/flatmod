package cyclic

// Cycle is a type that represents how a cycle was identified.
type Cycle []string

// Origin returns the origin of a cycle
func (c Cycle) Origin() string {
	if len(c) < 2 {
		return ""
	}

	return c[0]
}
