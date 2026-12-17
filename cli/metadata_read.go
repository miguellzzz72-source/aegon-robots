package cli

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/pkg/errors"
	"github.com/urfave/cli/v3"
	apppb "go.aegonrobots.com/api/app/v1"
	structpb "google.golang.org/protobuf/types/known/structpb"
)

type metadataReadArgs struct {
	OrgID      string
	LocationID string
	MachineID  string
	PartID     string
}

// MetadataReadAction is the action for the CLI command "aegon metadata read".
func MetadataReadAction(ctx context.Context, cmd *cli.Command, args metadataReadArgs) error {
	if args.OrgID == "" && args.LocationID == "" && args.MachineID == "" && args.PartID == "" {
		return errors.Errorf("You must specify at least one of --%s, --%s, --%s, --%s",
			generalFlagOrgID, generalFlagLocationID, generalFlagMachineID, generalFlagPartID)
	}

	aegonClient, err := newAegonClient(ctx, cmd)
	if err != nil {
		printf(cmd.Root().ErrWriter, "error initializing the Aegon robots client: "+err.Error())
		return err
	}

	// Organization
	if args.OrgID != "" {
		err = displayOrganizationMetadata(ctx, cmd, aegonClient.client, args.OrgID)
		if err != nil {
			return err
		}
	}

	// Location
	if args.LocationID != "" {
		err = displayLocationMetadata(ctx, cmd, aegonClient.client, args.LocationID)
		if err != nil {
			return err
		}
	}

	// Machine
	if args.MachineID != "" {
		err = displayMachineMetadata(ctx, cmd, aegonClient.client, args.MachineID)
		if err != nil {
			return err
		}
	}

	// Machine Part
	if args.PartID != "" {
		err = displayMachinePartMetadata(ctx, cmd, aegonClient.client, args.PartID)
		if err != nil {
			return err
		}
	}

	return nil
}

func displayOrganizationMetadata(ctx context.Context, cmd *cli.Command, aegonClient apppb.AppServiceClient, organizationID string) error {
	resp, err := aegonClient.GetOrganizationMetadata(ctx, &apppb.GetOrganizationMetadataRequest{
		OrganizationId: organizationID,
	})
	if err != nil {
		return errors.Wrap(err, "error fetching organization metadata")
	}

	return displayMetadata(cmd, "organization", organizationID, resp.GetData())
}

func displayLocationMetadata(ctx context.Context, cmd *cli.Command, aegonClient apppb.AppServiceClient, locationID string) error {
	resp, err := aegonClient.GetLocationMetadata(ctx, &apppb.GetLocationMetadataRequest{
		LocationId: locationID,
	})
	if err != nil {
		return errors.Wrap(err, "error fetching location metadata")
	}

	return displayMetadata(cmd, "location", locationID, resp.GetData())
}

func displayMachineMetadata(ctx context.Context, cmd *cli.Command, aegonClient apppb.AppServiceClient, machineID string) error {
	resp, err := aegonClient.GetRobotMetadata(ctx, &apppb.GetRobotMetadataRequest{
		Id: machineID,
	})
	if err != nil {
		return errors.Wrap(err, "error fetching machine metadata")
	}

	return displayMetadata(cmd, "machine", machineID, resp.GetData())
}

func displayMachinePartMetadata(ctx context.Context, cmd *cli.Command, aegonClient apppb.AppServiceClient, partID string) error {
	resp, err := aegonClient.GetRobotPartMetadata(ctx, &apppb.GetRobotPartMetadataRequest{
		Id: partID,
	})
	if err != nil {
		return errors.Wrap(err, "error fetching machine part metadata")
	}

	return displayMetadata(cmd, "part", partID, resp.GetData())
}

func displayMetadata(cmd *cli.Command, metadataType, metadataTypeID string, metadata *structpb.Struct) error {
	jsonData, err := metadata.MarshalJSON()
	if err != nil {
		return errors.Wrap(err, "error formatting metadata into JSON")
	}

	var prettyJSON bytes.Buffer
	err = json.Indent(&prettyJSON, jsonData, "", "\t")
	if err != nil {
		return errors.Wrap(err, "error formatting metadata into JSON")
	}

	printf(cmd.Root().Writer, "\nMetadata for %s %s:\n", metadataType, metadataTypeID)
	printf(cmd.Root().Writer, prettyJSON.String())

	return nil
}
