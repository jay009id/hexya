// Copyright 2016 NDP Systèmes. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config

import (
	"os"
	"path/filepath"

	"github.com/hexya-erp/hexya/src/models"
	"github.com/spf13/viper"
)

func init() {
	// Read configuration file (if any)
	viper.SetConfigName("hexya")
	viper.AddConfigPath("/etc/hexya/")
	viper.AddConfigPath("$HOME/.hexya")
	// Also look for hexya.toml in the current directory and parent directories
	viper.AddConfigPath(".")
	viper.AddConfigPath("..")
	viper.AddConfigPath("../..")
	viper.ReadInConfig()

	// Also read .env file from common locations if available
	readDotEnvFile(".")
	readDotEnvFile("..")
}

// readDotEnvFile reads a .env file from the given directory into viper.
func readDotEnvFile(dir string) {
	envFile := filepath.Join(dir, ".env")
	if _, err := os.Stat(envFile); err == nil {
		v := viper.New()
		v.SetConfigFile(envFile)
		v.SetConfigType("env")
		if err := v.ReadInConfig(); err == nil {
			for _, key := range v.AllKeys() {
				viper.Set(key, v.Get(key))
			}
		}
	}
}

// GetConnectionParams returns the database connection parameters
// read from environment variables, .env file, or hexya.toml.
// It checks both HEXYA_DB_* environment variables and DB.* viper settings.
func GetConnectionParams() models.ConnectionParams {
	params := models.ConnectionParams{
		Driver: "postgres",
		SSLMode: "disable",
	}

	// Driver
	if v := os.Getenv("HEXYA_DB_DRIVER"); v != "" {
		params.Driver = v
	} else if v := viper.GetString("DB.Driver"); v != "" {
		params.Driver = v
	} else if v := viper.GetString("hexya_db_driver"); v != "" {
		params.Driver = v
	}

	// User
	if v := os.Getenv("HEXYA_DB_USER"); v != "" {
		params.User = v
	} else if v := viper.GetString("DB.User"); v != "" {
		params.User = v
	} else if v := viper.GetString("hexya_db_user"); v != "" {
		params.User = v
	} else {
		params.User = "hexya"
	}

	// Password
	if v := os.Getenv("HEXYA_DB_PASSWORD"); v != "" {
		params.Password = v
	} else if v := viper.GetString("DB.Password"); v != "" {
		params.Password = v
	} else if v := viper.GetString("hexya_db_password"); v != "" {
		params.Password = v
	} else {
		params.Password = "hexya"
	}

	// Host
	if v := os.Getenv("HEXYA_DB_HOST"); v != "" {
		params.Host = v
	} else if v := viper.GetString("DB.Host"); v != "" {
		params.Host = v
	} else if v := viper.GetString("hexya_db_host"); v != "" {
		params.Host = v
	} else {
		params.Host = "localhost"
	}

	// Port
	if v := os.Getenv("HEXYA_DB_PORT"); v != "" {
		params.Port = v
	} else if v := viper.GetString("DB.Port"); v != "" {
		params.Port = v
	} else if v := viper.GetString("hexya_db_port"); v != "" {
		params.Port = v
	} else {
		params.Port = "5432"
	}

	// DBName
	if v := os.Getenv("HEXYA_DB_NAME"); v != "" {
		params.DBName = v
	} else if v := viper.GetString("DB.Name"); v != "" {
		params.DBName = v
	} else if v := viper.GetString("hexya_db_name"); v != "" {
		params.DBName = v
	}

	// SSLMode
	if v := os.Getenv("HEXYA_DB_SSLMODE"); v != "" {
		params.SSLMode = v
	} else if v := viper.GetString("DB.SSLMode"); v != "" {
		params.SSLMode = v
	} else if v := viper.GetString("hexya_db_sslmode"); v != "" {
		params.SSLMode = v
	}

	// SSLCert
	if v := os.Getenv("HEXYA_DB_SSLCERT"); v != "" {
		params.SSLCert = v
	} else if v := viper.GetString("DB.SSLCert"); v != "" {
		params.SSLCert = v
	}

	// SSLKey
	if v := os.Getenv("HEXYA_DB_SSLKEY"); v != "" {
		params.SSLKey = v
	} else if v := viper.GetString("DB.SSLKey"); v != "" {
		params.SSLKey = v
	}

	// SSLCA
	if v := os.Getenv("HEXYA_DB_SSLCA"); v != "" {
		params.SSLCA = v
	} else if v := viper.GetString("DB.SSLCA"); v != "" {
		params.SSLCA = v
	}

	return params
}

// GetTestDBPrefix returns the prefix for test database names.
func GetTestDBPrefix() string {
	if v := os.Getenv("HEXYA_DB_PREFIX"); v != "" {
		return v
	}
	if v := viper.GetString("Test.Prefix"); v != "" {
		return v
	}
	if v := viper.GetString("hexya_db_prefix"); v != "" {
		return v
	}
	return "hexya"
}

// KeepTestDB returns true if the test database should be kept after tests.
func KeepTestDB() bool {
	if os.Getenv("HEXYA_KEEP_TEST_DB") != "" {
		return true
	}
	if viper.GetBool("Test.KeepDB") {
		return true
	}
	if viper.GetBool("hexya_keep_test_db") {
		return true
	}
	return false
}

// IsDebug returns true if debug mode is enabled.
func IsDebug() bool {
	if os.Getenv("HEXYA_DEBUG") != "" {
		return true
	}
	if viper.GetBool("Debug") {
		return true
	}
	return false
}

// IsTestLogEnabled returns true if test logging is enabled.
func IsTestLogEnabled() bool {
	return os.Getenv("HEXYA_LOG") != ""
}
