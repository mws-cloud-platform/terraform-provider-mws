package mmysql

import (
	_ "embed"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	mmysqltest "go.mws.cloud/terraform-provider-mws/service/resources/mmysql/acctest"
)

var (
	//go:embed testdata/database.tf
	databaseTF string
	//go:embed testdata/datasource/database.tf
	databaseDataSourceTF string
)

func TestDatabaseSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(DatabaseSuite))
}

type DatabaseSuite struct {
	BaseClusterSuite
}

func (s *DatabaseSuite) TestDatabase() {
	ctx := s.T().Context()

	database := utils.RandResourceName("db")

	tc, err := mmysqltest.DatabaseTestCase(ctx, s.SDK)
	s.Require().NoError(err)

	tc.ResourceConfig = fmt.Sprintf(databaseTF,
		s.clusterName,
		database,
	)
	tc.DataSourceConfig = fmt.Sprintf(databaseDataSourceTF, s.clusterName, database)

	s.BuildAndRun(ctx, tc)
}
