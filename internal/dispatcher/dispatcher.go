package dispatcher

// Dispatcher sends a message to a single destination address.
type Dispatcher interface {
	// Send delivers content to the given address (email address, phone number, etc.).
	Send(to, content string) error
}
