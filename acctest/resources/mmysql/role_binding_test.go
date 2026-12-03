package mmysql

import (
	_ "embed"
	"fmt"
	"testing"

	helper "github.com/hashicorp/terraform-plugin-sdk/helper/acctest"
	"github.com/stretchr/testify/suite"
	"go.mws.cloud/go-sdk/pkg/apimodels/sensitive"
	mmysqlclient "go.mws.cloud/go-sdk/service/mmysql/client"
	mmysqlmodel "go.mws.cloud/go-sdk/service/mmysql/model"
	mmysqlsdk "go.mws.cloud/go-sdk/service/mmysql/sdk"

	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	mmysqltest "go.mws.cloud/terraform-provider-mws/service/resources/mmysql/acctest"
)

var (
	//go:embed testdata/role_binding.tf
	roleBindingTF string
	//go:embed testdata/role_binding_updated.tf
	roleBindingUpdatedTF string
	//go:embed testdata/datasource/role_binding.tf
	roleBindingDataSourceTF string
)

func TestRoleBindingSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(RoleBindingSuite))
}

type RoleBindingSuite struct {
	BaseClusterSuite

	userSDK     *mmysqlsdk.MysqlClusterUser
	databaseSDK *mmysqlsdk.MysqlClusterDatabase

	userName     string
	databaseName string

	user     *mmysqlmodel.MysqlClusterUserOptionalResponse
	database *mmysqlmodel.MysqlClusterDatabaseOptionalResponse
}

func (s *RoleBindingSuite) SetupSuite() {
	var err error

	ctx := s.T().Context()
	s.BaseClusterSuite.SetupSuite()

	s.userName = utils.RandResourceName("user")
	s.databaseName = utils.RandResourceName("db")

	s.userSDK, err = mmysqlsdk.NewMysqlClusterUser(ctx, s.SDK)
	s.Require().NoError(err)

	s.databaseSDK, err = mmysqlsdk.NewMysqlClusterDatabase(ctx, s.SDK)
	s.Require().NoError(err)

	s.user, err = s.userSDK.CreateClusterUser(ctx, mmysqlclient.UpsertClusterUserRequest{
		Cluster: s.clusterName,
		User:    s.userName,
		Body: mmysqlmodel.MysqlClusterUserRequest{
			Spec: mmysqlmodel.MysqlClusterUserSpecRequest{
				Password: sensitive.New(helper.RandString(16)),
			},
		},
	})
	s.Require().NoError(err)
	s.T().Logf("user %q created", s.userName)

	s.database, err = s.databaseSDK.CreateDatabase(ctx, mmysqlclient.UpsertDatabaseRequest{
		Cluster:  s.clusterName,
		Database: s.databaseName,
		Body: mmysqlmodel.MysqlClusterDatabaseRequest{
			Spec: mmysqlmodel.MysqlClusterDatabaseSpecRequest{
				DeletionProtection: new(false),
			},
		},
	})
	s.Require().NoError(err)
	s.T().Logf("database %q created", s.databaseName)
}

func (s *RoleBindingSuite) TearDownSuite() {
	ctx := s.T().Context()

	if err := s.databaseSDK.DeleteDatabase(ctx, mmysqlclient.DeleteDatabaseRequest{
		Cluster:  s.clusterName,
		Database: s.databaseName,
	}, mmysqlclient.WithWait()); err != nil {
		s.T().Logf(
			"database %q deletion failed: %v",
			s.databaseName,
			err,
		)
	} else {
		s.T().Logf(
			"database %q deleted",
			s.databaseName,
		)
	}

	if err := s.userSDK.DeleteClusterUser(ctx, mmysqlclient.DeleteClusterUserRequest{
		Cluster: s.clusterName,
		User:    s.userName,
	}, mmysqlclient.WithWait()); err != nil {
		s.T().Logf(
			"user %q deletion failed: %v",
			s.userName,
			err,
		)
	} else {
		s.T().Logf(
			"user %q deleted",
			s.userName,
		)
	}

	s.BaseClusterSuite.TearDownSuite()
}

func (s *RoleBindingSuite) TestRoleBinding() {
	ctx := s.T().Context()

	roleBinding := utils.RandResourceName("role-binding")

	tc, err := mmysqltest.RoleBindingTestCase(ctx, s.SDK)
	s.Require().NoError(err)

	tc.ResourceConfig = fmt.Sprintf(roleBindingTF,
		s.clusterName,
		roleBinding,
		s.user.GetMetadata().GetId().ID(),
		s.database.GetMetadata().GetId().ID(),
	)
	tc.UpdatedResourceConfig = fmt.Sprintf(roleBindingUpdatedTF,
		s.clusterName,
		roleBinding,
		s.user.GetMetadata().GetId().ID(),
		s.database.GetMetadata().GetId().ID(),
	)
	tc.DataSourceConfig = fmt.Sprintf(roleBindingDataSourceTF, s.clusterName, roleBinding)

	s.BuildAndRun(ctx, tc)
}
