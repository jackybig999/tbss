package main

import (
	"path/filepath"
	"testing"
)

func TestDatabasePathConfiguration(t *testing.T) {
	tests := []struct {
		name         string
		dbDir        string
		mldataPath   string
		userdataPath string
		wantMldata   string
		wantUserdata string
	}{
		{
			name:         "default directory",
			wantMldata:   filepath.Join("database", "mldata.db"),
			wantUserdata: filepath.Join("database", "userdata.db"),
		},
		{
			name:         "custom directory fallback",
			dbDir:        filepath.Join("custom", "data"),
			wantMldata:   filepath.Join("custom", "data", "mldata.db"),
			wantUserdata: filepath.Join("custom", "data", "userdata.db"),
		},
		{
			name:         "explicit paths override directory",
			dbDir:        "ignored",
			mldataPath:   filepath.Join("explicit", "rules.db"),
			userdataPath: filepath.Join("explicit", "users.db"),
			wantMldata:   filepath.Join("explicit", "rules.db"),
			wantUserdata: filepath.Join("explicit", "users.db"),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("DB_DIR", test.dbDir)
			t.Setenv("MLDATA_PATH", test.mldataPath)
			t.Setenv("USERDATA_PATH", test.userdataPath)
			config := LoadConfig()
			if config.MldataPath != test.wantMldata {
				t.Errorf("MLDATA_PATH = %q，期望 %q", config.MldataPath, test.wantMldata)
			}
			if config.UserdataPath != test.wantUserdata {
				t.Errorf("USERDATA_PATH = %q，期望 %q", config.UserdataPath, test.wantUserdata)
			}
		})
	}
}
