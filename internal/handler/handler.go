package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/supportr-ai/bland-integration-go/internal/bland"
	"github.com/supportr-ai/bland-integration-go/internal/models"
	"github.com/supportr-ai/bland-integration-go/internal/twilio"
)

type Handler struct {
	twilio *twilio.Client
	bland  *bland.Client
	logger *slog.Logger
}

func NewHandler(twilioClient *twilio.Client, blandClient *bland.Client) *Handler {
	return &Handler{
		twilio: twilioClient,
		bland:  blandClient,
		logger: slog.Default(),
	}
}

// PurchaseNumber godoc
// @Summary Purchase and register a phone number
// @Description Search, purchase, and register a phone number with Bland AI
// @Tags numbers
// @Accept json
// @Produce json
// @Param request body models.PurchaseNumberRequest true "Purchase request"
// @Success 200 {object} models.PurchaseNumberResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/numbers/purchase [post]
func (h *Handler) PurchaseNumber(w http.ResponseWriter, r *http.Request) {
	var req models.PurchaseNumberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.CountryCode == "" {
		req.CountryCode = "AU"
	}

	numbers, err := h.twilio.SearchAvailableNumbers(r.Context(), req.CountryCode, req.AreaCode, req.PhoneType)
	if err != nil {
		h.logger.Error("search numbers failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to search numbers")
		return
	}

	if len(numbers) == 0 {
		h.writeError(w, http.StatusNotFound, "no available numbers found")
		return
	}

	purchased, err := h.twilio.PurchasePhoneNumber(r.Context(), numbers[0].PhoneNumber)
	if err != nil {
		h.logger.Error("purchase number failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to purchase number")
		return
	}

	if _, err := h.bland.InsertBYOCNumber(r.Context(), []string{purchased.PhoneNumber}); err != nil {
		h.logger.Error("byoc insert failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to register number with bland")
		return
	}

	integrateReq := &models.InboundIntegrationRequest{
		PathwayID:       req.PathwayID,
		WaitForGreeting: false,
	}

	if _, err := h.bland.IntegratePhoneNumber(r.Context(), purchased.PhoneNumber, integrateReq); err != nil {
		h.logger.Error("integrate number failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to integrate number with bland")
		return
	}

	h.writeJSON(w, http.StatusOK, models.PurchaseNumberResponse{
		PhoneNumber: purchased.PhoneNumber,
		Config: models.BlandSettings{
			Enabled:   true,
			PathwayID: req.PathwayID,
		},
	})
}

// IntegrateNumber godoc
// @Summary Integrate an existing phone number
// @Description Configure an existing phone number with Bland AI
// @Tags numbers
// @Accept json
// @Produce json
// @Param phone_number path string true "Phone number in E.164 format (URL encoded)"
// @Param request body models.IntegrateNumberRequest true "Integration configuration"
// @Success 200 {object} models.IntegrateNumberResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/numbers/{phone_number}/integrate [post]
func (h *Handler) IntegrateNumber(w http.ResponseWriter, r *http.Request) {
	phoneNumber := r.PathValue("phone_number")
	if phoneNumber == "" {
		h.writeError(w, http.StatusBadRequest, "phone number is required")
		return
	}

	var req models.IntegrateNumberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	integrateReq := &models.InboundIntegrationRequest{
		PathwayID:             req.PathwayID,
		Webhook:               req.Webhook,
		Voice:                 req.Voice,
		Model:                 req.Model,
		Label:                 req.Label,
		WaitForGreeting:       req.WaitForGreeting,
		InterruptionThreshold: req.InterruptionThreshold,
		Timezone:              req.Timezone,
		RequestData:           req.RequestData,
		DynamicData:           req.DynamicData,
	}

	if _, err := h.bland.IntegratePhoneNumber(r.Context(), phoneNumber, integrateReq); err != nil {
		h.logger.Error("integrate number failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to integrate number")
		return
	}

	h.writeJSON(w, http.StatusOK, models.IntegrateNumberResponse{
		PhoneNumber: phoneNumber,
		Success:     true,
	})
}

// GetNumberConfig godoc
// @Summary Get phone number configuration
// @Description Retrieve the current configuration for a phone number
// @Tags numbers
// @Produce json
// @Param phone_number path string true "Phone number in E.164 format (URL encoded)"
// @Success 200 {object} models.PhoneNumberInfo
// @Failure 400 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /api/v1/numbers/{phone_number} [get]
func (h *Handler) GetNumberConfig(w http.ResponseWriter, r *http.Request) {
	phoneNumber := r.PathValue("phone_number")
	if phoneNumber == "" {
		h.writeError(w, http.StatusBadRequest, "phone number is required")
		return
	}

	config, err := h.bland.GetPhoneNumberConfig(r.Context(), phoneNumber)
	if err != nil {
		h.logger.Error("get config failed", "error", err)
		h.writeError(w, http.StatusInternalServerError, "failed to get number config")
		return
	}

	h.writeJSON(w, http.StatusOK, models.PhoneNumberInfo{
		PhoneNumber:  phoneNumber,
		IsIntegrated: true,
		PathwayID:    config.PathwayID,
		Webhook:      config.Webhook,
		Voice:        config.Voice,
		Model:        config.Model,
	})
}

// Health godoc
// @Summary Health check
// @Description Check if the server is running
// @Tags health
// @Produce json
// @Success 200 {object} models.HealthResponse
// @Router /health [get]
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{"error": message})
}
