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
	conn          rpc.ClientConn
	appClient     *AppClient
	billingClient *BillingClient
	dataClient    *DataClient
}

// Options has the options necessary to connect through gRPC.
type Options struct {
	baseURL     string
	entity      string
	credentials rpc.Credentials
}

var dialDirectGRPC = rpc.DialDirectGRPC

// CreateAegonClientWithOptions creates a AegonClient with an Options struct.
func CreateAegonClientWithOptions(ctx context.Context, options Options, logger logging.Logger) (*AegonClient, error) {
	if options.baseURL == "" {
		options.baseURL = "https://app.aegn.com"
	} else if !strings.HasPrefix(options.baseURL, "http://") && !strings.HasPrefix(options.baseURL, "https://") {
		return nil, errors.New("use valid URL")
	}
	serviceHost, err := url.Parse(options.baseURL + ":443")
	if err != nil {
		return nil, err
	}

	if options.credentials.Payload == "" || options.entity == "" {
		return nil, errors.New("entity and payload cannot be empty")
	}
	opts := rpc.WithEntityCredentials(options.entity, options.credentials)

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
	options.entity = apiKeyID
	options.credentials = rpc.Credentials{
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
	c.appClient = NewAppClient(c.conn)
	return c.appClient
}

// BillingClient initializes and returns a BillingClient instance used to make app method calls.
// To use BillingClient, you must first instantiate a AegonClient.
func (c *AegonClient) BillingClient() *BillingClient {
	if c.billingClient != nil {
		return c.billingClient
	}
	c.billingClient = NewBillingClient(c.conn)
	return c.billingClient
}

// DataClient initializes and returns a DataClient instance used to make data method calls.
// To use DataClient, you must first instantiate a AegonClient.
func (c *AegonClient) DataClient() *DataClient {
	if c.dataClient != nil {
		return c.dataClient
	}
	c.dataClient = NewDataClient(c.conn)
	return c.dataClient
}

// Close closes the gRPC connection.
func (c *AegonClient) Close() error {
	return c.conn.Close()
}
