package models

type BYOCInsertRequest struct {
	Numbers []string `json:"numbers"`
}

type BYOCInsertResponse struct {
	Success bool     `json:"success"`
	Numbers []string `json:"numbers"`
	Message string   `json:"message,omitempty"`
}

type InboundIntegrationRequest struct {
	PathwayID             string                 `json:"pathway_id"`
	Webhook               string                 `json:"webhook,omitempty"`
	Voice                 string                 `json:"voice,omitempty"`
	Model                 string                 `json:"model,omitempty"`
	Label                 string                 `json:"label,omitempty"`
	WaitForGreeting       bool                   `json:"wait_for_greeting"`
	InterruptionThreshold int                    `json:"interruption_threshold,omitempty"`
	Timezone              string                 `json:"timezone,omitempty"`
	RequestData           map[string]interface{} `json:"request_data,omitempty"`
	DynamicData           []DynamicDataConfig    `json:"dynamic_data,omitempty"`
}

type InboundIntegrationResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type DynamicDataConfig struct {
	URL    string                 `json:"url"`
	Method string                 `json:"method"`
	Cache  bool                   `json:"cache"`
	Body   map[string]interface{} `json:"body,omitempty"`
}

type PhoneNumberConfig struct {
	PathwayID            string                 `json:"pathway_id"`
	Webhook              string                 `json:"webhook"`
	Voice                string                 `json:"voice"`
	Model                string                 `json:"model"`
	Label                string                 `json:"label"`
	WaitForGreeting      bool                   `json:"wait_for_greeting"`
	InterruptionThreshold int                   `json:"interruption_threshold"`
	Timezone             string                 `json:"timezone"`
	RequestData          map[string]interface{} `json:"request_data"`
	DynamicData          []DynamicDataConfig    `json:"dynamic_data"`
}

type RecordingResponse struct {
	CallID  string `json:"call_id"`
	URL     string `json:"url"`
	Status  string `json:"status"`
}
