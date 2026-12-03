package mmysql

import (
	"context"
	_ "embed"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	mmysqltest "go.mws.cloud/terraform-provider-mws/service/resources/mmysql/acctest"
)

var (
	//go:embed testdata/cluster.tf
	clusterTF string
	//go:embed testdata/datasource/cluster.tf
	clusterDataSourceTF string
)

func TestStandaloneClusterSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(StandaloneClusterSuite))
}

type StandaloneClusterSuite struct {
	BaseSuite
}

func (s *StandaloneClusterSuite) TestStandaloneCluster() {
	ctx := s.T().Context()

	clusterSDK, err := mmysqlsdk.NewMysqlCluster(ctx, s.SDK)
	s.Require().NoError(err)

	tc, err := mmysqltest.ClusterTestCase(ctx, s.SDK)
	s.Require().NoError(err)

	clusterName := utils.RandResourceName("cluster")
	tc.ResourceConfig = fmt.Sprintf(clusterTF,
		clusterName,
		s.Network.GetMetadata().GetId().ID(),
		s.primaryEndpointAddress.GetMetadata().GetId().ID(),
	)
	tc.DataSourceConfig = fmt.Sprintf(clusterDataSourceTF, clusterName)
	tc.ResourceExists = func(ctx context.Context, _ string) error {
		return waitForClusterReady(ctx, clusterSDK, clusterName)
	}

	s.BuildAndRun(ctx, tc)
}
