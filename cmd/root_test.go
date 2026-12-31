package cmd

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestInitConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Cleanup(viper.Reset)
	viper.Set("ezbk.token", "test-token")
	if err := initConfigCmd.RunE(initConfigCmd, nil); err != nil {
		t.Fatal(err)
	}

	cfg := viper.New()
	cfg.SetConfigFile("config.yaml")
	if err := cfg.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	if cfg.GetString("ezbk.token") != "test-token" || !cfg.GetBool("ui.convert_totals") {
		t.Fatal("missing token or UI default")
	}

	var exists viper.ConfigFileAlreadyExistsError
	if err := initConfigCmd.RunE(initConfigCmd, nil); !errors.As(err, &exists) {
		t.Fatalf("expected existing file error, got %v", err)
	}
}
