package cronjobs

import "testing"

func TestNewCronParserSupportsDescriptorsAndFields(t *testing.T) {
	p := NewCronParser()

	valid := []string{
		"@every 10s",
		"@every 1m30s",
		"@hourly",
		"@daily",
		"*/10 * * * * *",
		"*/5 * * * *",
	}
	for _, expr := range valid {
		if _, err := p.Parse(expr); err != nil {
			t.Errorf("expected %q to be valid, got error: %v", expr, err)
		}
	}

	invalid := []string{
		"",
		"@invalid",
		"not a cron",
	}
	for _, expr := range invalid {
		if _, err := p.Parse(expr); err == nil {
			t.Errorf("expected %q to fail parsing", expr)
		}
	}
}
