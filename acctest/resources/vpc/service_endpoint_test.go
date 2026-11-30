package vpc

import (
	_ "embed"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	vpcref "go.mws.cloud/go-sdk/service/resources/references/vpc"
	vpcclient "go.mws.cloud/go-sdk/service/vpc/client"
	vpcmodel "go.mws.cloud/go-sdk/service/vpc/model"
	vpcsdk "go.mws.cloud/go-sdk/service/vpc/sdk"

	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	vpctest "go.mws.cloud/terraform-provider-mws/service/resources/vpc/acctest"
)

var (
	//go:embed testdata/service_endpoint.tf
	serviceEndpointTF string
	//go:embed testdata/datasource/service_endpoint.tf
	serviceEndpointDataSourceTF string
)

func TestServiceEndpointSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ServiceEndpointSuite))
}

type ServiceEndpointSuite struct {
	BaseSubnetSuite

	addressSDK *vpcsdk.Address

	serviceEndpointName string
	internalAddressName string
	internalAddressID   string
}

func (s *ServiceEndpointSuite) SetupSuite() {
	var err error

	ctx := s.T().Context()
	s.BaseSubnetSuite.SetupSuite()

	s.serviceEndpointName = utils.RandResourceName("service-endpoint")
	s.internalAddressName = s.serviceEndpointName + "-address"

	s.addressSDK, err = vpcsdk.NewAddress(ctx, s.SDK)
	s.Require().NoError(err)

	subnetRef, err := vpcref.ParseSubnetRef(ctx, s.Subnet.GetMetadata().GetId().ID())
	s.Require().NoError(err)

	internalAddress, err := s.addressSDK.CreateAddress(ctx, vpcclient.UpsertAddressRequest{
		Network: s.NetworkName,
		Address: s.internalAddressName,
		Body: &vpcmodel.AddressRequest{
			Spec: vpcmodel.VpcAddressSpecRequest{
				Subnet: subnetRef,
			},
		},
	})
	s.Require().NoError(err)
	s.T().Logf("address %q created", s.internalAddressName)
	s.internalAddressID = internalAddress.GetMetadata().GetId().ID()
}

func (s *ServiceEndpointSuite) TearDownSuite() {
	ctx := s.T().Context()

	if err := s.addressSDK.DeleteAddress(ctx, vpcclient.DeleteAddressRequest{
		Network: s.NetworkName,
		Address: s.internalAddressName,
	}, vpcclient.WithWait()); err != nil {
		s.T().Logf("address %q deletion failed: %v", s.internalAddressName, err)
	} else {
		s.T().Logf("address %q deleted", s.internalAddressName)
	}

	s.BaseSubnetSuite.TearDownSuite()
}

func (s *ServiceEndpointSuite) TestServiceEndpoint() {
	ctx := s.T().Context()

	tc, err := vpctest.ServiceEndpointTestCase(ctx, s.SDK)
	s.Require().NoError(err)

	tc.ResourceConfig = fmt.Sprintf(serviceEndpointTF,
		s.serviceEndpointName,
		s.NetworkName,
		s.internalAddressID,
	)
	s.T().Log(tc.ResourceConfig)

	tc.DataSourceConfig = fmt.Sprintf(serviceEndpointDataSourceTF, s.serviceEndpointName, s.NetworkName)

	s.BuildAndRun(ctx, tc)
}
