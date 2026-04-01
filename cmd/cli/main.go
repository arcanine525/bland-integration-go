package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/supportr-ai/bland-integration-go/config"
	"github.com/supportr-ai/bland-integration-go/internal/bland"
	"github.com/supportr-ai/bland-integration-go/internal/models"
	"github.com/supportr-ai/bland-integration-go/internal/twilio"
)

var (
	cfgFile string
	verbose bool
)

var rootCmd = &cobra.Command{
	Use:   "bland-cli",
	Short: "Bland AI phone number management CLI",
}

var purchaseCmd = &cobra.Command{
	Use:   "purchase",
	Short: "Purchase and register a phone number",
	RunE:  runPurchase,
}

var integrateCmd = &cobra.Command{
	Use:   "integrate --phone <number> --pathway <id>",
	Short: "Integrate an existing phone number with Bland AI",
	RunE:  runIntegrate,
}

var verifyCmd = &cobra.Command{
	Use:   "verify --phone <number>",
	Short: "Verify phone number configuration",
	RunE:  runVerify,
}

var (
	purchaseCountry  string
	purchaseArea     string
	purchaseType     string
	purchasePathway  string
	integratePhone   string
	integratePathway string
	integrateWebhook string
	integrateVoice   string
	integrateModel   string
	verifyPhone      string
)

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .env)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")

	purchaseCmd.Flags().StringVar(&purchaseCountry, "country", "AU", "country code (AU, US, CA)")
	purchaseCmd.Flags().StringVar(&purchaseArea, "area-code", "", "area code")
	purchaseCmd.Flags().StringVar(&purchaseType, "type", "Mobile", "phone type (Mobile, Local)")
	purchaseCmd.Flags().StringVar(&purchasePathway, "pathway", "", "pathway ID (required)")
	purchaseCmd.MarkFlagRequired("pathway")

	integrateCmd.Flags().StringVar(&integratePhone, "phone", "", "phone number (required)")
	integrateCmd.Flags().StringVar(&integratePathway, "pathway", "", "pathway ID (required)")
	integrateCmd.Flags().StringVar(&integrateWebhook, "webhook", "", "webhook URL")
	integrateCmd.Flags().StringVar(&integrateVoice, "voice", "nat", "voice ID")
	integrateCmd.Flags().StringVar(&integrateModel, "model", "enhanced", "model ID")
	integrateCmd.MarkFlagRequired("phone")
	integrateCmd.MarkFlagRequired("pathway")

	verifyCmd.Flags().StringVar(&verifyPhone, "phone", "", "phone number (required)")
	verifyCmd.MarkFlagRequired("phone")

	rootCmd.AddCommand(purchaseCmd)
	rootCmd.AddCommand(integrateCmd)
	rootCmd.AddCommand(verifyCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func loadConfig() (*config.Config, *twilio.Client, *bland.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("load config: %w", err)
	}

	if purchasePathway != "" && cfg.Bland.DefaultPathwayID == "" {
		cfg.Bland.DefaultPathwayID = purchasePathway
	}

	twilioClient := twilio.NewClient(cfg.Twilio.AccountSID, cfg.Twilio.AuthToken, cfg.Twilio.AddressSID, cfg.Twilio.BundleSID)
	blandClient := bland.NewClient(cfg.Bland.APIKey, cfg.Bland.EncryptedKey, cfg.Bland.APIURL, cfg.Bland.Timeout)

	return cfg, twilioClient, blandClient, nil
}

func runPurchase(cmd *cobra.Command, args []string) error {
	cfg, twilioClient, blandClient, err := loadConfig()
	if err != nil {
		return err
	}

	ctx := context.Background()

	fmt.Printf("Searching for available numbers in %s...\n", purchaseCountry)

	numbers, err := twilioClient.SearchAvailableNumbers(ctx, purchaseCountry, purchaseArea, purchaseType)
	if err != nil {
		return fmt.Errorf("search numbers: %w", err)
	}

	if len(numbers) == 0 {
		return fmt.Errorf("no available numbers found")
	}

	fmt.Printf("Found %d numbers. Purchasing %s...\n", len(numbers), numbers[0].PhoneNumber)

	purchased, err := twilioClient.PurchasePhoneNumber(ctx, numbers[0].PhoneNumber)
	if err != nil {
		return fmt.Errorf("purchase number: %w", err)
	}

	fmt.Printf("Purchased %s. Registering with Bland AI...\n", purchased.PhoneNumber)

	if _, err := blandClient.InsertBYOCNumber(ctx, []string{purchased.PhoneNumber}); err != nil {
		return fmt.Errorf("register with bland: %w", err)
	}

	fmt.Printf("Registered with Bland AI. Configuring...\n")

	pathwayID := purchasePathway

	if pathwayID == "" {
		pathwayID = cfg.Bland.DefaultPathwayID
	}

	integrateReq := &models.InboundIntegrationRequest{
		PathwayID:       pathwayID,
		WaitForGreeting: false,
	}

	if _, err := blandClient.IntegratePhoneNumber(ctx, purchased.PhoneNumber, integrateReq); err != nil {
		return fmt.Errorf("integrate number: %w", err)
	}

	fmt.Printf("Phone number %s is ready for use\n", purchased.PhoneNumber)
	return nil
}

func runIntegrate(cmd *cobra.Command, args []string) error {
	_, _, blandClient, err := loadConfig()
	if err != nil {
		return err
	}

	ctx := context.Background()

	integrateReq := &models.InboundIntegrationRequest{
		PathwayID:       integratePathway,
		Webhook:         integrateWebhook,
		Voice:           integrateVoice,
		Model:           integrateModel,
		WaitForGreeting: false,
	}

	fmt.Printf("Integrating %s with Bland AI...\n", integratePhone)

	if _, err := blandClient.IntegratePhoneNumber(ctx, integratePhone, integrateReq); err != nil {
		return fmt.Errorf("integrate number: %w", err)
	}

	fmt.Printf("Phone number %s integrated successfully\n", integratePhone)
	return nil
}

func runVerify(cmd *cobra.Command, args []string) error {
	_, _, blandClient, err := loadConfig()
	if err != nil {
		return err
	}

	ctx := context.Background()

	fmt.Printf("Fetching configuration for %s...\n", verifyPhone)

	config, err := blandClient.GetPhoneNumberConfig(ctx, verifyPhone)
	if err != nil {
		return fmt.Errorf("get config: %w", err)
	}

	fmt.Println("Configuration:")
	fmt.Printf("  Pathway ID: %s\n", config.PathwayID)
	fmt.Printf("  Webhook:    %s\n", config.Webhook)
	fmt.Printf("  Voice:      %s\n", config.Voice)
	fmt.Printf("  Model:      %s\n", config.Model)

	return nil
}
