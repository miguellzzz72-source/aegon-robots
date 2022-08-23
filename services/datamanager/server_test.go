package datamanager_test

import (
	"context"
	"errors"
	"testing"

	"go.aegonrobots.com/test"

	pb "go.aegonrobots.com/rdk/proto/api/service/datamanager/v1"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/datamanager"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils/inject"
	rutils "go.aegonrobots.com/rdk/utils"
)

func newServer(resourceMap map[resource.Name]interface{}) (pb.DataManagerServiceServer, error) {
	omSvc, err := subtype.New(resourceMap)
	if err != nil {
		return nil, err
	}
	return datamanager.NewServer(omSvc), nil
}

func TestServerSync(t *testing.T) {
	tests := map[string]struct {
		resourceMap   map[resource.Name]interface{}
		expectedError error
	}{
		"missing datamanager": {
			resourceMap:   map[resource.Name]interface{}{},
			expectedError: errors.New("resource \"rdk:service:data_manager/DataManager1\" not found"),
		},
		"not datamanager": {
			resourceMap: map[resource.Name]interface{}{
				datamanager.Named(testDataManagerServiceName): "not datamanager",
			},
			expectedError: rutils.NewUnimplementedInterfaceError("datamanager.Service", "string"),
		},
		"returns error": {
			resourceMap: map[resource.Name]interface{}{
				datamanager.Named(testDataManagerServiceName): &inject.DataManagerService{
					SyncFunc: func(
						ctx context.Context,
					) error {
						return errors.New("fake sync error")
					},
				},
			},
			expectedError: errors.New("fake sync error"),
		},
		"returns response": {
			resourceMap: map[resource.Name]interface{}{
				datamanager.Named(testDataManagerServiceName): &inject.DataManagerService{
					SyncFunc: func(
						ctx context.Context,
					) error {
						return nil
					},
				},
			},
			expectedError: nil,
		},
	}

	syncRequest := &pb.SyncRequest{Name: testDataManagerServiceName}
	// put resource
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			resourceMap := tc.resourceMap
			server, err := newServer(resourceMap)
			test.That(t, err, test.ShouldBeNil)
			_, err = server.Sync(context.Background(), syncRequest)
			if tc.expectedError != nil {
				test.That(t, err, test.ShouldBeError, tc.expectedError)
			} else {
				test.That(t, err, test.ShouldBeNil)
			}
		})
	}
}
