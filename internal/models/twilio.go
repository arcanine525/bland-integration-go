package models

type PhoneNumberSearchRequest struct {
	CountryCode string `json:"country_code"`
	AreaCode    string `json:"area_code"`
	PhoneType   string `json:"phone_type"`
}

type PhoneNumber struct {
	SID          string `json:"sid"`
	PhoneNumber  string `json:"phone_number"`
	FriendlyName string `json:"friendly_name"`
}

type PhoneNumberListResponse struct {
	AvailablePhoneNumbers []PhoneNumber `json:"available_phone_numbers"`
}

type PurchasePhoneNumberRequest struct {
	PhoneNumber string `json:"phone_number"`
	AddressSID  string `json:"address_sid"`
	BundleSID   string `json:"bundle_sid"`
}

type IncomingPhoneNumberResponse struct {
	SID         string `json:"sid"`
	PhoneNumber string `json:"phone_number"`
	Status      string `json:"status"`
}
