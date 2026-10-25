package auth

import (
	"fmt"
	"os"

	"github.com/sanity-io/litter"

	"github.com/TheoBrigitte/kimsufi-notifier/cmd/flag"
	"github.com/TheoBrigitte/kimsufi-notifier/pkg/kimsufi"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	Cmd = &cobra.Command{
		Use:   "auth",
		Short: "Authenticate",
		Long:  "Verify authentication",
		RunE:  runner,
	}

	ovhAppKeyEnvVarName      string
	ovhAppSecretEnvVarName   string
	ovhConsumerKeyEnvVarName string
)

func init() {
	Cmd.PersistentFlags().StringVar(&ovhAppKeyEnvVarName, "ovh-app-key", "OVH_APP_KEY", "environement variable name for OVH API application key")
	Cmd.PersistentFlags().StringVar(&ovhAppSecretEnvVarName, "ovh-app-secret", "OVH_APP_SECRET", "environement variable name for OVH API application secret")
	Cmd.PersistentFlags().StringVar(&ovhConsumerKeyEnvVarName, "ovh-consumer-key", "OVH_CONSUMER_KEY", "environement variable name for OVH API consumer key")
}

func runner(cmd *cobra.Command, args []string) error {
	ovhSubsidiary := cmd.Flag(flag.CountryFlagName).Value.String()

	// Validate command arguments
	if ovhSubsidiary == "" {
		return fmt.Errorf("--country is required")
	}

	// Initialize kimsufi service
	endpoint := cmd.Flag(flag.OVHAPIEndpointFlagName).Value.String()
	k, err := kimsufi.NewService(endpoint, log.StandardLogger(), nil)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	// Read OVH API credentials from environment
	appKey := os.Getenv(cmd.Flag("ovh-app-key").Value.String())
	if appKey == "" {
		return fmt.Errorf("%s env var is required", cmd.Flag("ovh-app-key").Value.String())
	}
	appSecret := os.Getenv(cmd.Flag("ovh-app-secret").Value.String())
	if appSecret == "" {
		return fmt.Errorf("%s env var is required", cmd.Flag("ovh-app-secret").Value.String())
	}
	consumerKey := os.Getenv(cmd.Flag("ovh-consumer-key").Value.String())
	if consumerKey == "" {
		return fmt.Errorf("%s env var is required", cmd.Flag("ovh-consumer-key").Value.String())
	}

	// Authenticate
	client, err := k.WithAuth(appKey, appSecret, consumerKey)
	if err != nil {
		return fmt.Errorf("WithAuth: %w", err)
	}

	currentCredential, err := client.GetCurrentCredential()
	if err != nil {
		return fmt.Errorf("WithAuth: %w", err)
	}

	l := litter.Options{
		StripPackageNames: true,
		FormatTime:        true,
	}
	l.Dump(currentCredential)

	return nil
}
