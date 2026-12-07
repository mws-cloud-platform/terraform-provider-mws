package examples

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
	"go.mws.cloud/terraform-provider-mws/acctest/utils"
	"go.mws.cloud/terraform-provider-mws/internal/acctest"
)

var existingResources = map[string]bool{
	"mws_resmanager_region":                true,
	"mws_resmanager_regions":               true,
	"mws_resmanager_zone":                  true,
	"mws_resmanager_zones":                 true,
	"mws_resmanager_project_role_bindings": true,
	"mws_gpt_model":                        true,
	"mws_compute_vm_type":                  true,
	"mws_compute_vm_types":                 true,
	"mws_iam_role":                         true,
	"mws_iam_roles":                        true,
	"mws_mk8s_release_channels":            true,
	"mws_mk8s_versions":                    true,
}

func TestDataSourcesExamples(t *testing.T) {
	t.Parallel()

	providerConfig := string(acctest.NewEmptyProviderConfig("mws").Bytes())

	root, err := filepath.Abs("../../examples/data-sources")
	require.NoError(t, err)

	names, err := listExampleResources(root)
	require.NoError(t, err)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(filepath.Join(root, name, "data-source.tf"))
			require.NoError(t, err)

			step := resource.TestStep{
				Config: providerConfig + "\n" + string(data),
			}
			if !existingResources[name] {
				step.ExpectError = regexp.MustCompile("(?i).*not.(found|exist).*")
			}

			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: utils.ProtoV6ProviderFactories(),
				Steps:                    []resource.TestStep{step},
			})
		})
	}
}
