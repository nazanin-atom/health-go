package feature_test

import (
	"testing"

	"app/tests"
)

func TestTokenIssuanceRateLimitsOneAccountAcrossSourceIPs(t *testing.T) {
	client := tests.New(t)
	user, password := createAPITokenUser(t, client)
	asciiID := *user.NationalID
	persianID := "۱۲۳۴۵۶۷۸۹۱"

	ips := []string{
		"198.51.100.10",
		"198.51.100.11",
		"198.51.100.12",
		"198.51.100.13",
		"198.51.100.14",
	}
	for i, ip := range ips {
		nationalID := asciiID
		if i%2 == 1 {
			nationalID = persianID
		}
		client.WithIP(ip).PostJSON("/api/tokens", map[string]any{
			"national_id": nationalID,
			"password":    "wrong-password",
		}).AssertUnauthorized()
	}

	client.WithIP("198.51.100.15").PostJSON("/api/tokens", map[string]any{
		"national_id": asciiID,
		"password":    password,
	}).AssertStatus(429)

	otherUser, otherPassword := createAPITokenUserWithNationalID(t, client, "0013542419")
	client.WithIP("198.51.100.16").PostJSON("/api/tokens", map[string]any{
		"national_id": *otherUser.NationalID,
		"password":    otherPassword,
	}).AssertCreated()
}

func TestTokenIssuanceRateLimitsEachSourceIPBeforeValidation(t *testing.T) {
	client := tests.New(t)
	ip := "203.0.113.77"
	for range 5 {
		client.WithIP(ip).PostJSON("/api/tokens", map[string]any{
			"national_id": "1234567891",
		}).AssertUnprocessable()
	}

	client.WithIP(ip).PostJSON("/api/tokens", map[string]any{
		"national_id": "1234567891",
	}).AssertStatus(429)
}
