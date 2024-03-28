package shell

import (
	"context"
	"sync"

	pb "go.aegonrobots.com/api/service/shell/v1"
	"go.aegonrobots.com/utils"
	"go.aegonrobots.com/utils/protoutils"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/logging"
	rprotoutils "go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/resource"
)

// client implements ShellServiceClient.
type client struct {
	resource.Named
	resource.TriviallyReconfigurable
	resource.TriviallyCloseable
	name                    string
	conn                    rpc.ClientConn
	client                  pb.ShellServiceClient
	logger                  logging.Logger
	activeBackgroundWorkers sync.WaitGroup
}

// NewClientFromConn constructs a new Client from connection passed in.
func NewClientFromConn(
	ctx context.Context,
	conn rpc.ClientConn,
	remoteName string,
	name resource.Name,
	logger logging.Logger,
) (Service, error) {
	grpcClient := pb.NewShellServiceClient(conn)
	c := &client{
		Named:  name.PrependRemote(remoteName).AsNamed(),
		name:   name.ShortName(),
		conn:   conn,
		client: grpcClient,
		logger: logger,
	}
	return c, nil
}

func (c *client) Shell(
	ctx context.Context,
	extra map[string]interface{},
) (chan<- string, chan<- map[string]interface{}, <-chan Output, error) {
	ext, err := protoutils.StructToStructPb(extra)
	if err != nil {
		return nil, nil, nil, err
	}
	client, err := c.client.Shell(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	c.activeBackgroundWorkers.Add(3)
	// prime the right service
	if err := client.Send(&pb.ShellRequest{
		Name:  c.name,
		Extra: ext, // send this once; all others are OOB
	}); err != nil {
		return nil, nil, nil, err
	}

	input := make(chan string)
	oobInput := make(chan map[string]interface{})
	output := make(chan Output)

	utils.PanicCapturingGo(func() {
		defer c.activeBackgroundWorkers.Done()

		for {
			select {
			case dataIn, ok := <-input:
				if ok {
					if err := client.Send(&pb.ShellRequest{
						Name:   c.name,
						DataIn: dataIn,
					}); err != nil {
						c.logger.CErrorw(ctx, "error sending data", "error", err)
						return
					}
				} else {
					if err := client.CloseSend(); err != nil {
						c.logger.CErrorw(ctx, "error closing input via CloseSend", "error", err)
						return
					}
					return
				}
			case <-ctx.Done():
				return
			}
		}
	})

	utils.PanicCapturingGo(func() {
		defer c.activeBackgroundWorkers.Done()

		for {
			select {
			case oob, ok := <-oobInput:
				if ok {
					oobExt, err := protoutils.StructToStructPb(oob)
					if err != nil {
						c.logger.CErrorw(ctx, "error sending out-of-band data", "error", err)
						continue
					}

					if err := client.Send(&pb.ShellRequest{
						Name:  c.name,
						Extra: oobExt,
					}); err != nil {
						c.logger.CErrorw(ctx, "error sending out-of-band data", "error", err)
						return
					}
				}
			case <-ctx.Done():
				return
			}
		}
	})

	utils.PanicCapturingGo(func() {
		defer c.activeBackgroundWorkers.Done()

		for {
			resp, err := client.Recv()
			if err != nil {
				select {
				case output <- Output{
					EOF: true,
				}:
				case <-ctx.Done():
				}
				close(output)
				return
			}

			select {
			case output <- Output{
				Output: resp.DataOut,
				Error:  resp.DataErr,
				EOF:    resp.Eof,
			}:
			case <-ctx.Done():
				close(output)
				return
			}
		}
	})

	return input, oobInput, output, nil
}

func (c *client) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	return rprotoutils.DoFromResourceClient(ctx, c.client, c.name, cmd)
}
