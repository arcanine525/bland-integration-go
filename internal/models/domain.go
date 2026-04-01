package models

import "time"

// BlandSettings represents the Bland AI configuration for a phone number
type BlandSettings struct {
	Enabled      bool      `json:"enabled"`
	PathwayID    string    `json:"pathway_id"`
	WebhookURL   string    `json:"webhook_url,omitempty"`
	IntegratedAt time.Time `json:"integrated_at,omitempty"`
	Voice        string    `json:"voice,omitempty"`
	Language     string    `json:"language,omitempty"`
	Model        string    `json:"model,omitempty"`
}

// PurchaseNumberRequest represents the request to purchase a phone number
type PurchaseNumberRequest struct {
	CountryCode string `json:"country_code" example:"AU"`
	AreaCode    string `json:"area_code,omitempty" example:"02"`
	PhoneType   string `json:"phone_type,omitempty" example:"Mobile"`
	PathwayID   string `json:"pathway_id" example:"uuid-pathway-id"`
}

// PurchaseNumberResponse represents the response after purchasing a number
type PurchaseNumberResponse struct {
	PhoneNumber string        `json:"phone_number" example:"+61412345678"`
	Config      BlandSettings `json:"config"`
}

// IntegrateNumberRequest represents the request to integrate a phone number
type IntegrateNumberRequest struct {
	PathwayID             string                 `json:"pathway_id" example:"uuid-pathway-id"`
	Webhook               string                 `json:"webhook,omitempty" example:"https://your-server.com/webhook"`
	Voice                 string                 `json:"voice,omitempty" example:"nat"`
	Model                 string                 `json:"model,omitempty" example:"enhanced"`
	Label                 string                 `json:"label,omitempty" example:"customer@example.com"`
	WaitForGreeting       bool                   `json:"wait_for_greeting"`
	InterruptionThreshold int                    `json:"interruption_threshold,omitempty" example:"200"`
	Timezone              string                 `json:"timezone,omitempty" example:"Australia/Sydney"`
	RequestData           map[string]interface{} `json:"request_data,omitempty"`
	DynamicData           []DynamicDataConfig    `json:"dynamic_data,omitempty"`
}

// IntegrateNumberResponse represents the response after integrating a number
type IntegrateNumberResponse struct {
	PhoneNumber string `json:"phone_number" example:"+61412345678"`
	Success     bool   `json:"success"`
	Message     string `json:"message,omitempty"`
}

// PhoneNumberInfo represents information about a phone number
type PhoneNumberInfo struct {
	PhoneNumber  string `json:"phone_number" example:"+61412345678"`
	IsIntegrated bool   `json:"is_integrated"`
	PathwayID    string `json:"pathway_id,omitempty" example:"uuid-pathway-id"`
	Webhook      string `json:"webhook,omitempty" example:"https://your-server.com/webhook"`
	Voice        string `json:"voice,omitempty" example:"nat"`
	Model        string `json:"model,omitempty" example:"enhanced"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request body"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}
