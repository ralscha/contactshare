package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestContactCardEscapesText(t *testing.T) {
	old := config
	t.Cleanup(func() { config = old })
	config = Config{Name: "Smith, Pat; Jr.\nOffice", BaseURL: "https://example.org/?a=1;b=2"}
	response := httptest.NewRecorder()
	vcardHandler(response, httptest.NewRequest("GET", "/contact.vcf", nil))
	card := response.Body.String()
	for _, want := range []string{"FN:Smith\\, Pat\\; Jr.\\nOffice\r\n", "N:Smith\\, Pat\\; Jr.\\nOffice;;;;\r\n", "URL:https://example.org/?a=1;b=2\r\n", "END:VCARD\r\n"} {
		if !strings.Contains(card, want) {
			t.Errorf("card missing %q", want)
		}
	}
}
