package mmysql

import (
	_ "embed"
	"fmt"
	"testing"

	helper "github.com/hashicorp/terraform-plugin-sdk/helper/acctest"
	"github.com/stretchr/testify/suite"

	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	mmysqltest "go.mws.cloud/terraform-provider-mws/service/resources/mmysql/acctest"
)

var (
	//go:embed testdata/user.tf
	userTF string
	//go:embed testdata/user_updated.tf
	userUpdatedTF string
	//go:embed testdata/datasource/user.tf
	userDataSourceTF string
)

func TestUserSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(UserSuite))
}

type UserSuite struct {
	BaseClusterSuite
}

func (s *UserSuite) TestUser() {
	ctx := s.T().Context()

	user := utils.RandResourceName("user")
	password := helper.RandString(16)
	updatedPassword := helper.RandString(16)

	tc, err := mmysqltest.UserTestCase(ctx, s.SDK)
	s.Require().NoError(err)

	tc.ResourceConfig = fmt.Sprintf(userTF,
		s.clusterName,
		user,
		password,
	)
	tc.UpdatedResourceConfig = fmt.Sprintf(userUpdatedTF,
		s.clusterName,
		user,
		updatedPassword,
	)
	tc.DataSourceConfig = fmt.Sprintf(userDataSourceTF, s.clusterName, user)

	s.BuildAndRun(ctx, tc)
}
