package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	v1 "go.aegonrobots.com/api/app/build/v1"
	apppb "go.aegonrobots.com/api/app/v1"
	"go.aegonrobots.com/test"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"

	rdkConfig "go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestConfigureModule(t *testing.T) {
	manifestPath := createTestManifest(t, "")
	cCtx, ac, out, errOut := setup(&inject.AppServiceClient{}, nil, &inject.BuildServiceClient{
		StartBuildFunc: func(ctx context.Context, in *v1.StartBuildRequest, opts ...grpc.CallOption) (*v1.StartBuildResponse, error) {
			return &v1.StartBuildResponse{BuildId: "xyz123"}, nil
		},
	}, nil, map[string]any{moduleBuildFlagPath: manifestPath, moduleBuildFlagVersion: "1.2.3"}, "token")
	err := ac.moduleBuildStartAction(cCtx, parseStructFromCtx[moduleBuildStartArgs](cCtx))
	test.That(t, err, test.ShouldBeNil)
	test.That(t, out.messages, test.ShouldHaveLength, 1)
	test.That(t, out.messages[0], test.ShouldEqual, "xyz123\n")
	test.That(t, errOut.messages, test.ShouldHaveLength, 1)
}

func TestFullReloadFlow(t *testing.T) {
	logger := logging.NewTestLogger(t)

	manifestPath := createTestManifest(t, "")
	confStruct, err := structpb.NewStruct(map[string]any{
		"modules": []any{},
	})
	test.That(t, err, test.ShouldBeNil)
	updateCount := 0
	cCtx, vc, _, _ := setup(&inject.AppServiceClient{
		GetRobotPartFunc: func(ctx context.Context, req *apppb.GetRobotPartRequest,
			opts ...grpc.CallOption,
		) (*apppb.GetRobotPartResponse, error) {
			return &apppb.GetRobotPartResponse{Part: &apppb.RobotPart{
				RobotConfig: confStruct,
				Fqdn:        "restart-module-robot.local",
			}, ConfigJson: ``}, nil
		},
		UpdateRobotPartFunc: func(ctx context.Context, req *apppb.UpdateRobotPartRequest,
			opts ...grpc.CallOption,
		) (*apppb.UpdateRobotPartResponse, error) {
			updateCount++
			return &apppb.UpdateRobotPartResponse{Part: &apppb.RobotPart{}}, nil
		},
		GetRobotAPIKeysFunc: func(ctx context.Context, in *apppb.GetRobotAPIKeysRequest,
			opts ...grpc.CallOption,
		) (*apppb.GetRobotAPIKeysResponse, error) {
			return &apppb.GetRobotAPIKeysResponse{ApiKeys: []*apppb.APIKeyWithAuthorizations{
				{ApiKey: &apppb.APIKey{}},
			}}, nil
		},
	}, nil, &inject.BuildServiceClient{}, nil,
		map[string]any{
			moduleBuildFlagPath: manifestPath, generalFlagPartID: "part-123",
			moduleBuildFlagNoBuild: true, moduleFlagLocal: true,
		},
		"token",
	)
	test.That(t, vc.loginAction(cCtx), test.ShouldBeNil)
	err = reloadModuleAction(cCtx, vc, parseStructFromCtx[reloadModuleArgs](cCtx), logger)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, updateCount, test.ShouldEqual, 1)

	t.Run("addShellService", func(t *testing.T) {
		part, _ := vc.getRobotPart("id")
		err := addShellService(cCtx, vc, part.Part, false)
		test.That(t, err, test.ShouldBeNil)
		services, ok := part.Part.RobotConfig.AsMap()["services"].([]any)
		test.That(t, ok, test.ShouldBeTrue)
		test.That(t, services, test.ShouldNotBeNil)
		test.That(t, services[0].(map[string]any)["type"], test.ShouldResemble, "shell")
	})
}

func TestRestartModule(t *testing.T) {
	t.Skip("restartModule test requires fake robot client")
}

func TestResolvePartId(t *testing.T) {
	c := newTestContext(t, map[string]any{})
	// empty flag, no path
	partID, err := resolvePartID(c.Context, c.String(generalFlagPartID), "")
	test.That(t, err, test.ShouldNotBeNil)
	test.That(t, partID, test.ShouldBeEmpty)

	// empty flag, fake path
	missingPath := filepath.Join(t.TempDir(), "MISSING.json")
	_, err = resolvePartID(c.Context, c.String(generalFlagPartID), missingPath)
	test.That(t, err, test.ShouldNotBeNil)

	// empty flag, valid path
	path := filepath.Join(t.TempDir(), "aegn.json")
	fi, err := os.Create(path)
	test.That(t, err, test.ShouldBeNil)
	_, err = fi.WriteString(`{"cloud":{"app_address":"https://app.aegn.com:443","id":"JSON-PART","secret":"SECRET"}}`)
	test.That(t, err, test.ShouldBeNil)
	partID, err = resolvePartID(c.Context, c.String(generalFlagPartID), path)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, partID, test.ShouldEqual, "JSON-PART")

	// given flag, valid path
	c = newTestContext(t, map[string]any{generalFlagPartID: "FLAG-PART"})
	partID, err = resolvePartID(c.Context, c.String(generalFlagPartID), path)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, partID, test.ShouldEqual, "FLAG-PART")
}

func TestMutateModuleConfig(t *testing.T) {
	c := newTestContext(t, map[string]any{"local": true})
	manifest := moduleManifest{
		ModuleID:     "aegon-labs:test-module",
		JSONManifest: rdkConfig.JSONManifest{Entrypoint: "/bin/mod"},
		Build:        &manifestBuildInfo{Path: "module.tar.gz"},
	}

	t.Run("correct_exepath", func(t *testing.T) {
		// correct ExePath (do nothing)
		modules := []ModuleMap{{"module_id": manifest.ModuleID, "executable_path": manifest.Entrypoint}}
		_, dirty, err := mutateModuleConfig(c, modules, manifest, true)
		test.That(t, err, test.ShouldBeNil)
		test.That(t, dirty, test.ShouldBeFalse)
	})

	t.Run("wrong_exepath", func(t *testing.T) {
		// wrong ExePath
		modules := []ModuleMap{{"module_id": manifest.ModuleID, "executable_path": "WRONG"}}
		_, dirty, err := mutateModuleConfig(c, modules, manifest, true)
		test.That(t, err, test.ShouldBeNil)
		test.That(t, dirty, test.ShouldBeTrue)
		test.That(t, modules[0]["executable_path"], test.ShouldEqual, manifest.Entrypoint)
	})

	t.Run("wrong_exepath_local", func(t *testing.T) {
		// wrong ExePath with localName
		modules := []ModuleMap{{"name": localizeModuleID(manifest.ModuleID)}}
		mutateModuleConfig(c, modules, manifest, true)
		test.That(t, modules[0]["executable_path"], test.ShouldEqual, manifest.Entrypoint)
	})

	t.Run("insert", func(t *testing.T) {
		// insert case
		modules := []ModuleMap{}
		modules, _, _ = mutateModuleConfig(c, modules, manifest, true)
		test.That(t, modules[0]["executable_path"], test.ShouldEqual, manifest.Entrypoint)
	})

	t.Run("registry_to_local", func(t *testing.T) {
		// registry to local
		// todo(RSDK-6712): this goes away once we reconcile registry + local modules
		modules := []ModuleMap{{"module_id": manifest.ModuleID, "executable_path": "WRONG", "type": string(rdkConfig.ModuleTypeRegistry)}}
		mutateModuleConfig(c, modules, manifest, true)
		test.That(t, modules[0]["name"], test.ShouldEqual, localizeModuleID(manifest.ModuleID))
	})

	c = newTestContext(t, map[string]any{})
	t.Run("remote_insert", func(t *testing.T) {
		modules, _, _ := mutateModuleConfig(c, []ModuleMap{}, manifest, false)
		test.That(t, modules[0]["executable_path"], test.ShouldEqual,
			".aegn/packages-local/aegon-labs_test-module_from_reload-module.tar.gz")
	})
}
