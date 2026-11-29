package dispatcher

import (
	"fmt"

	"github.com/DanielMino19/notifyhub/internal/config"
)

type whatsappDispatcher struct {
	twilioDispatcher
}

func newWhatsAppDispatcher(cfg *config.Config) Dispatcher {
	return &whatsappDispatcher{
		twilioDispatcher: twilioDispatcher{
			accountSID: cfg.TwilioSID,
			authToken:  cfg.TwilioToken,
			from:       fmt.Sprintf("whatsapp:%s", cfg.TwilioFromWhatsApp),
		},
	}
}

func (d *whatsappDispatcher) Send(to, content string) error {
	return d.twilioPost(d.from, fmt.Sprintf("whatsapp:%s", to), content)
}
