package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestValidateExposeFlags_WithName(t *testing.T) {
	t.Cleanup(resetExposeFlagsForTest)

	t.Run("rejects with name and prefix together", func(t *testing.T) {
		resetExposeFlagsForTest()
		exposeName = "my-app"
		exposeNamePrefix = "team"

		_, err := validateExposeFlags(newExposeValidationCommand(), "8080")

		require.EqualError(t, err, "--with-name and --with-name-prefix are mutually exclusive")
	})

	t.Run("accepts valid exact name", func(t *testing.T) {
		resetExposeFlagsForTest()
		exposeName = "my-app"

		port, err := validateExposeFlags(newExposeValidationCommand(), "8080")

		require.NoError(t, err)
		require.Equal(t, uint64(8080), port)
	})

	t.Run("rejects invalid exact name", func(t *testing.T) {
		resetExposeFlagsForTest()
		exposeName = "Invalid"

		_, err := validateExposeFlags(newExposeValidationCommand(), "8080")

		require.EqualError(t, err, `invalid name "Invalid": must be lowercase alphanumeric with optional hyphens, 1-32 characters`)
	})
}

func newExposeValidationCommand() *cobra.Command {
	cmd := &cobra.Command{}
	cmd.Flags().String("with-password", "", "")
	cmd.Flags().StringSlice("with-user-groups", nil, "")
	cmd.Flags().Uint16("with-external-port", 0, "")
	return cmd
}

func resetExposeFlagsForTest() {
	exposePin = ""
	exposePassword = ""
	exposeUserGroups = nil
	exposeDomain = ""
	exposeName = ""
	exposeNamePrefix = ""
	exposeProtocol = "http"
	exposeExternalPort = 0
}
