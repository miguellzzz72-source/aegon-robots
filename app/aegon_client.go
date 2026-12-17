// Package app contains all logic needed for communication and interaction with app.
package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/utils"
)

// AegonClient is a gRPC client for method calls to Aegon robots app.
type AegonClient struct {
	conn               rpc.ClientConn
	appClient          *AppClient
	billingClient      *BillingClient
	dataClient         *DataClient
	mlTrainingClient   *MLTrainingClient
	provisioningClient *ProvisioningClient
}

// Options has the options necessary to connect through gRPC.
type Options struct {
	BaseURL     string
	Entity      string
	Credentials rpc.Credentials
	DialOptions []rpc.DialOption
}

var dialDirectGRPC = rpc.DialDirectGRPC

// CreateAegonClientWithOptions creates a AegonClient with an Options struct.
func CreateAegonClientWithOptions(ctx context.Context, options Options, logger logging.Logger) (*AegonClient, error) {
	if options.BaseURL == "" {
		options.BaseURL = "https://app.aegonrobots.com"
	} else if !strings.HasPrefix(options.BaseURL, "http://") && !strings.HasPrefix(options.BaseURL, "https://") {
		return nil, errors.New("use valid URL")
	}
	if !strings.HasSuffix(options.BaseURL, ":443") {
		options.BaseURL += ":443"
	}
	serviceHost, err := url.Parse(options.BaseURL)
	if err != nil {
		return nil, err
	}

	var conn rpc.ClientConn
	if len(options.DialOptions) > 0 {
		conn, err = dialDirectGRPC(ctx, serviceHost.Host, logger, options.DialOptions...)
		if err != nil {
			return nil, err
		}
	} else {
		if options.Credentials.Payload == "" || options.Entity == "" {
			return nil, errors.New("entity and payload cannot be empty")
		}
		opts := rpc.WithEntityCredentials(options.Entity, options.Credentials)
		conn, err = dialDirectGRPC(ctx, serviceHost.Host, logger, opts)
		if err != nil {
			return nil, err
		}
	}
	return &AegonClient{conn: conn}, nil
}

// WithDialOptions creates a new Options struct with the given dial options.
func WithDialOptions(opts ...rpc.DialOption) Options {
	return Options{
		DialOptions: opts,
	}
}

// CreateAegonClientWithAPIKey creates a AegonClient with an API key.
func CreateAegonClientWithAPIKey(
	ctx context.Context, options Options, apiKey, apiKeyID string, logger logging.Logger,
) (*AegonClient, error) {
	options.Entity = apiKeyID
	options.Credentials = rpc.Credentials{
		Type:    rpc.CredentialsTypeAPIKey,
		Payload: apiKey,
	}
	return CreateAegonClientWithOptions(ctx, options, logger)
}

// CreateAegonClientFromEnvVars creates a AegonClient using credentials set in the environment
// as `AEGON_API_KEY` and `AEGON_API_KEY_ID`. These will typically be set by the module manager
// and this API is primarily intended for use within modular resources, though can be used
// in another context so long as the user manually sets the appropriate env vars.
func CreateAegonClientFromEnvVars(ctx context.Context, options *Options, logger logging.Logger) (*AegonClient, error) {
	if options == nil {
		options = &Options{}
	}

	apiKey := os.Getenv(utils.APIKeyEnvVar)
	apiKeyID := os.Getenv(utils.APIKeyIDEnvVar)
	var unset []string
	if apiKey == "" {
		unset = append(unset, utils.APIKeyEnvVar)
	}
	if apiKeyID == "" {
		unset = append(unset, utils.APIKeyIDEnvVar)
	}
	if len(unset) > 0 {
		return nil, fmt.Errorf("%s must be set to a non-empty value", strings.Join(unset, " and "))
	}

	return CreateAegonClientWithAPIKey(ctx, *options, apiKey, apiKeyID, logger)
}

// ConnectFromCLIToken creates a AegonClient using cached CLI credentials.
func ConnectFromCLIToken(ctx context.Context, logger logging.Logger) (*AegonClient, error) {
	c, err := utils.ConfigFromPath(utils.GetCLICachePath())
	if err != nil {
		return nil, err
	}

	dopts, err := c.DialOptions()
	if err != nil {
		return nil, err
	}

	return CreateAegonClientWithOptions(ctx, WithDialOptions(dopts...), logger)
}

// AppClient initializes and returns an AppClient instance used to make app method calls.
// To use AppClient, you must first instantiate a AegonClient.
func (c *AegonClient) AppClient() *AppClient {
	if c.appClient != nil {
		return c.appClient
	}
	c.appClient = newAppClient(c.conn)
	return c.appClient
}

// BillingClient initializes and returns a BillingClient instance used to make app method calls.
// To use BillingClient, you must first instantiate a AegonClient.
func (c *AegonClient) BillingClient() *BillingClient {
	if c.billingClient != nil {
		return c.billingClient
	}
	c.billingClient = newBillingClient(c.conn)
	return c.billingClient
}

// DataClient initializes and returns a DataClient instance used to make data method calls.
// To use DataClient, you must first instantiate a AegonClient.
func (c *AegonClient) DataClient() *DataClient {
	if c.dataClient != nil {
		return c.dataClient
	}
	c.dataClient = newDataClient(c.conn)
	return c.dataClient
}

// MLTrainingClient initializes and returns a MLTrainingClient instance used to make ML training method calls.
// To use MLTrainingClient, you must first instantiate a AegonClient.
func (c *AegonClient) MLTrainingClient() *MLTrainingClient {
	if c.mlTrainingClient != nil {
		return c.mlTrainingClient
	}
	c.mlTrainingClient = newMLTrainingClient(c.conn)
	return c.mlTrainingClient
}

// ProvisioningClient initializes and returns a ProvisioningClient instance used to make provisioning method calls.
// To use ProvisioningClient, you must first instantiate a AegonClient.
func (c *AegonClient) ProvisioningClient() *ProvisioningClient {
	if c.provisioningClient != nil {
		return c.provisioningClient
	}
	c.provisioningClient = newProvisioningClient(c.conn)
	return c.provisioningClient
}

// Close closes the gRPC connection.
func (c *AegonClient) Close() error {
	return c.conn.Close()
}
