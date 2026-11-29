package dispatcher

import (
	"fmt"

	"github.com/DanielMino19/notifyhub/internal/config"
)

// New returns the correct Dispatcher implementation for the given channel type.
func New(channelType string, cfg *config.Config) (Dispatcher, error) {
	switch channelType {
	case "email":
		return newEmailDispatcher(cfg), nil
	case "sms":
		return newSMSDispatcher(cfg), nil
	case "whatsapp":
		return newWhatsAppDispatcher(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported channel type: %s", channelType)
	}
}
