package mmysql

import (
	"context"
	"time"

	"go.mws.cloud/go-sdk/mws/wait"
	"go.mws.cloud/go-sdk/pkg/apimodels/units/bytesize"
	"go.mws.cloud/go-sdk/service/common/model"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"
	"go.mws.cloud/go-sdk/service/resources/references/compute"
	vpcref "go.mws.cloud/go-sdk/service/resources/references/vpc"
	vpcclient "go.mws.cloud/go-sdk/service/vpc/client"
	vpcmodel "go.mws.cloud/go-sdk/service/vpc/model"
	vpcsdk "go.mws.cloud/go-sdk/service/vpc/sdk"
	"go.mws.cloud/util-toolset/pkg/utils/ptr"

	"go.mws.cloud/terraform-provider-mws/acctest/resources/vpc"
	"go.mws.cloud/terraform-provider-mws/acctest/utils"
)

const (
	clusterCreateTimeout = 15 * time.Minute
	vmType               = "base-2-4"
	clusterVersion       = "8.4"
)

type BaseSuite struct {
	vpc.BaseSubnetSuite

	addressSDK *vpcsdk.Address

	primaryEndpointAddressName string
	primaryEndpointAddress     *vpcmodel.AddressOptionalResponse
}

func (s *BaseSuite) SetupSuite() {
	var err error

	ctx := s.T().Context()
	s.BaseSubnetSuite.SetupSuite()

	s.primaryEndpointAddressName = utils.RandResourceName("mmysql-primary-endpoint-address")

	s.addressSDK, err = vpcsdk.NewAddress(ctx, s.SDK)
	s.Require().NoError(err)

	subnetRef, err := vpcref.ParseSubnetRef(ctx, s.Subnet.GetMetadata().GetId().ID())
	s.Require().NoError(err)

	s.primaryEndpointAddress, err = s.addressSDK.CreateAddress(ctx, vpcclient.UpsertAddressRequest{
		Network: s.NetworkName,
		Address: s.primaryEndpointAddressName,
		Body: &vpcmodel.AddressRequest{
			Spec: vpcmodel.VpcAddressSpecRequest{
				Subnet: subnetRef,
			},
		},
	})
	s.Require().NoError(err)
	s.T().Logf("primary endpoint address %q created", s.primaryEndpointAddressName)
}

func (s *BaseSuite) TearDownSuite() {
	ctx := s.T().Context()

	if err := s.addressSDK.DeleteAddress(ctx, vpcclient.DeleteAddressRequest{
		Network: s.NetworkName,
		Address: s.primaryEndpointAddressName,
	}, vpcclient.WithWait()); err != nil {
		s.T().Logf(
			"primary endpoint address %q deletion failed: %v",
			s.primaryEndpointAddressName,
			err,
		)
	} else {
		s.T().Logf(
			"primary endpoint address %q deleted",
			s.primaryEndpointAddressName,
		)
	}

	s.BaseSubnetSuite.TearDownSuite()
}

type BaseClusterSuite struct {
	BaseSuite

	clusterSDK *mmysqlsdk.MysqlCluster

	clusterName string
	cluster     *mmysqlmodel.MysqlClusterOptionalResponse
}

func (s *BaseClusterSuite) SetupSuite() {
	var err error

	ctx := s.T().Context()
	s.BaseSuite.SetupSuite()

	s.clusterName = utils.RandResourceName("cluster")

	networkRef, err := vpcref.ParseNetworkRef(ctx, s.Network.GetMetadata().GetId().ID())
	s.Require().NoError(err)

	primaryEndpointAddressRef, err := vpcref.ParseAddressRef(ctx, s.primaryEndpointAddress.GetMetadata().GetId().ID())
	s.Require().NoError(err)

	s.clusterSDK, err = mmysqlsdk.NewMysqlCluster(ctx, s.SDK)
	s.Require().NoError(err)

	s.cluster, err = s.clusterSDK.CreateMysqlCluster(ctx, mmysqlclient.UpsertMysqlClusterRequest{
		Cluster: s.clusterName,
		Body: mmysqlmodel.MysqlClusterRequest{
			Spec: mmysqlmodel.MysqlClusterSpecRequest{
				Version: clusterVersion,
				Active:  true,
				Endpoints: []mmysqlmodel.MysqlClusterSpecEndpointRequest{{
					Name:    "primary-endpoint",
					Network: networkRef,
					PrimaryAddresses: []mmysqlmodel.MysqlClusterSpecEndpointNetworkAddressRequest{{
						Ref: new(primaryEndpointAddressRef),
					}},
				}},
				InstanceTemplate: mmysqlmodel.MysqlClusterSpecInstanceTemplateRequest{
					VmType: compute.NewMustVmTypeRef(vmType),
					Disk: mmysqlmodel.MysqlClusterSpecInstanceTemplateDataDiskSpecRequest{
						Size: bytesize.MustNewFromInt64(20, bytesize.GB),
						Type: mmysqlmodel.DataDiskType_NETWORK_STANDARD_SSD,
					},
				},
				Instances: []mmysqlmodel.MysqlClusterSpecInstanceRequest{{
					Count: 1,
					Zone:  new("ru-central1-a"),
				}},
			},
		},
	})
	s.Require().NoError(err)
	s.Require().NoError(waitForClusterReady(ctx, s.clusterSDK, s.clusterName))
	s.T().Logf("cluster %q created", s.clusterName)
}

func (s *BaseClusterSuite) TearDownSuite() {
	ctx := s.T().Context()

	_, err := s.clusterSDK.GetMysqlCluster(ctx, mmysqlclient.GetMysqlClusterRequest{
		Cluster: s.clusterName,
	}, mmysqlclient.WithWait())
	s.Assert().NoError(err)

	if err := s.clusterSDK.DeleteMysqlCluster(ctx, mmysqlclient.DeleteMysqlClusterRequest{
		Cluster: s.clusterName,
	}, mmysqlclient.WithWait()); err != nil {
		s.T().Logf(
			"cluster %q deletion failed: %v",
			s.clusterName,
			err,
		)
	} else {
		s.T().Logf(
			"cluster %q deleted",
			s.clusterName,
		)
	}

	s.BaseSuite.TearDownSuite()
}

func waitForClusterReady(ctx context.Context, clusterSDK *mmysqlsdk.MysqlCluster, cluster string) error {
	callback := func(ctx context.Context) (*mmysqlmodel.MysqlClusterOptionalResponse, bool, error) {
		response, err := clusterSDK.GetMysqlCluster(ctx, mmysqlclient.GetMysqlClusterRequest{Cluster: cluster})

		status := new(response.GetStatus().GetReady()).GetState()
		state := ptr.Value(response.GetStatus().GetState())
		health := ptr.Value(response.GetStatus().GetHealth())

		// Sometimes cluster can go from OK to PROCESSING, it happens because of
		// internal mmysql logic. As a workaround we can wait for RUNNING and
		// ALIVE state, in addition to OK reconciliation state.
		ok := status == model.ResourceStatusState_OK &&
			state == mmysqlmodel.MysqlClusterStatusState_RUNNING &&
			health == mmysqlmodel.MysqlClusterStatusHealth_ALIVE
		failed := status == model.ResourceStatusState_FAILED
		return response, ok || failed, err
	}

	waiter := wait.NewWaiter(callback, wait.WithTimeout(clusterCreateTimeout))
	_, err := waiter.Wait(ctx)
	return err
}
