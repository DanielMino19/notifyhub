package dispatcher

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/DanielMino19/notifyhub/internal/config"
)

// httpClient has a timeout so a slow provider cannot hang a request forever.
var httpClient = &http.Client{Timeout: 15 * time.Second}

type twilioDispatcher struct {
	accountSID string
	authToken  string
	from       string
}

func newSMSDispatcher(cfg *config.Config) Dispatcher {
	return &twilioDispatcher{
		accountSID: cfg.TwilioSID,
		authToken:  cfg.TwilioToken,
		from:       cfg.TwilioFromSMS,
	}
}

func (d *twilioDispatcher) Send(to, content string) error {
	return d.twilioPost(d.from, to, content)
}

func (d *twilioDispatcher) twilioPost(from, to, content string) error {
	apiURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", d.accountSID)

	body := url.Values{}
	body.Set("From", from)
	body.Set("To", to)
	body.Set("Body", content)

	req, err := http.NewRequest(http.MethodPost, apiURL, strings.NewReader(body.Encode()))
	if err != nil {
		return fmt.Errorf("twilio request: %w", err)
	}
	req.SetBasicAuth(d.accountSID, d.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("twilio send: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		var apiErr struct {
			Message string `json:"message"`
		}
		json.Unmarshal(raw, &apiErr) //nolint:errcheck
		return fmt.Errorf("twilio error %d: %s", resp.StatusCode, apiErr.Message)
	}

	return nil
}
