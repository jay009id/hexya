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

package models

import (
	"fmt"
	"os"
	"testing"

	"github.com/hexya-erp/hexya/src/tools/config"
	"github.com/hexya-erp/hexya/src/tools/logging"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

var TestAdapter dbAdapter

func TestMain(m *testing.M) {
	initializeTests()
	res := m.Run()
	tearDownTests()
	os.Exit(res)
}

func initializeTests() {
	fmt.Printf("Initializing database for models\n")
	params := config.GetConnectionParams()
	prefix := config.GetTestDBPrefix()

	dbName := fmt.Sprintf("%s_models_tests", prefix)

	viper.Set("LogLevel", "panic")
	if config.IsDebug() {
		viper.Set("Debug", true)
		viper.Set("LogLevel", "debug")
		viper.Set("LogStdout", true)
	}
	logging.Initialize()

	// Connect to the 'postgres' admin database to create/drop the test database
	adminParams := params
	adminParams.DBName = "postgres"
	admDB := sqlx.MustConnect(adminParams.Driver, adminParams.ConnectionString())
	admDB.MustExec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", dbName))
	admDB.MustExec(fmt.Sprintf("CREATE DATABASE %s", dbName))
	admDB.Close()

	params.DBName = dbName
	fmt.Printf("Connecting to DB with params: %+v\n", params)
	DBConnect(params)
	TestAdapter = adapters[db.DriverName()]
}

func tearDownTests() {
	DBClose()
	if config.KeepTestDB() {
		return
	}
	fmt.Printf("Tearing down database for models\n")
	params := config.GetConnectionParams()
	adminParams := params
	adminParams.DBName = "postgres"
	admDB := sqlx.MustConnect(adminParams.Driver, adminParams.ConnectionString())
	prefix := config.GetTestDBPrefix()
	dbName := fmt.Sprintf("%s_models_tests", prefix)
	admDB.MustExec(fmt.Sprintf("DROP DATABASE %s", dbName))
	admDB.Close()
}
