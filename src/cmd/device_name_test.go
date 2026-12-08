package cmd

import (
	"testing"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestLoadDeviceName(t *testing.T) {
	oldOS, oldName := config.AppOs, config.DeviceName
	defer func() { config.AppOs, config.DeviceName = oldOS, oldName }()
	fallback := "WA GoGate " + config.AppVersion
	for _, tc := range []struct{ env, flag, os, name string }{
		{"", "", "WA GoGate", fallback},
		{"   ", "", "WA GoGate", fallback},
		{"WA GoGate", "", "WA GoGate", "WA GoGate"},
		{"Office", "", "Office", "Office"},
		{"Office", "--os=Head Office", "Head Office", "Head Office"},
		{"Office", "--os=", "WA GoGate", fallback},
	} {
		cmd := &cobra.Command{}
		cmd.PersistentFlags().StringVar(&config.AppOs, "os", "WA GoGate", "")
		if tc.flag != "" {
			require.NoError(t, cmd.ParseFlags([]string{tc.flag}))
		}
		loadDeviceName(cmd, tc.env)
		require.Equal(t, tc.os, config.AppOs)
		require.Equal(t, tc.name, config.DeviceName)
	}
}
