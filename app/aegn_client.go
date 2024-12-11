// Package app contains all logic needed for communication and interaction with app.
package app

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/logging"
)

// AegonClient is a gRPC client for method calls to Aegon app.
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
}

var dialDirectGRPC = rpc.DialDirectGRPC

// CreateAegonClientWithOptions creates a AegonClient with an Options struct.
func CreateAegonClientWithOptions(ctx context.Context, options Options, logger logging.Logger) (*AegonClient, error) {
	if options.BaseURL == "" {
		options.BaseURL = "https://app.aegn.com"
	} else if !strings.HasPrefix(options.BaseURL, "http://") && !strings.HasPrefix(options.BaseURL, "https://") {
		return nil, errors.New("use valid URL")
	}
	serviceHost, err := url.Parse(options.BaseURL + ":443")
	if err != nil {
		return nil, err
	}

	if options.Credentials.Payload == "" || options.Entity == "" {
		return nil, errors.New("entity and payload cannot be empty")
	}
	opts := rpc.WithEntityCredentials(options.Entity, options.Credentials)

	conn, err := dialDirectGRPC(ctx, serviceHost.Host, logger, opts)
	if err != nil {
		return nil, err
	}
	return &AegonClient{conn: conn}, nil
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
