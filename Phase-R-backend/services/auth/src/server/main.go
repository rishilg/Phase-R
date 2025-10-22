package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	_ "github.com/Phase-R/Phase-R-backend/common/chassis/handlers"
	constant "github.com/Phase-R/Phase-R-backend/common/constants"
	"github.com/Phase-R/Phase-R-backend/common/database"
	"github.com/Phase-R/Phase-R-backend/common/migrate"
	"github.com/Phase-R/Phase-R-backend/common/utils"
	_ "github.com/Phase-R/Phase-R-backend/services/auth/chassis/handlers"
	"github.com/Phase-R/Phase-R-backend/services/auth/common"
	repository "github.com/Phase-R/Phase-R-backend/services/auth/repository"
	"github.com/Phase-R/Phase-R-backend/services/auth/resource"
	service "github.com/Phase-R/Phase-R-backend/services/auth/service"
	"github.com/Phase-R/Phase-R-backend/services/auth/social"
	_ "github.com/jackc/pgx/v4/stdlib"

	"github.com/go-chassis/go-archaius"
	"github.com/go-chassis/go-chassis/v2"
	"github.com/go-chassis/openlog"
)

// ServicsName holds the name of the service.
var ServicsName string

// getServices initializes and returns the AuthService with repository and social client.
func getServices() (service.AuthServiceInterface, error) {
	Repo := repository.AuthRepository{
		DBClient:  database.GetDatabase().Instance,
		DBName:    database.GetDatabase().Name,
		SQLClient: database.GetDatabase().SQLClient,
	}
	client, err := social.NewClient(time.Duration(time.Second * 15))
	if err != nil {
		return nil, err
	}
	return service.NewAuthService(&Repo, client), nil
}

// duplicateInArray finds duplicate error codes in the input list.
func duplicateInArray(arr []interface{}) []string {
	visited := make(map[string]bool)
	result := make(map[string]bool)
	for _, obj := range arr {
		errdetails := obj.(map[string]interface{})
		errcode := errdetails["errorcode"].(string)
		if visited[errcode] {
			result[errcode] = true
		} else {
			visited[errcode] = true
		}
	}
	res := []string{}
	for k := range result {
		res = append(res, k)
	}
	return res
}

// CheckandLoadErrors reads the error codes from config file and loads them into constant.Errorcodes.
// It also checks for duplicate error codes.
func CheckandLoadErrors() error {
	errbytes, err := os.ReadFile("./conf/errorcode.json")
	if err != nil {
		openlog.Error(err.Error())
		return err
	}
	errorslist := make([]any, 0)

	err = json.Unmarshal(errbytes, &errorslist)
	if err != nil {
		openlog.Error(err.Error())
		return err
	}

	dups := duplicateInArray(errorslist)
	if len(dups) > 0 {
		fmt.Println("Duplicates exists in Errorcode: ", dups)
		return errors.New("duplicates exists in errorcode")
	}

	for _, errs := range errorslist {
		ERROR := errs.(map[string]any)
		errcode := ERROR["errorcode"].(string)
		constant.Errorcodes[errcode] = ERROR
	}

	return nil
}

func main() {
	tempresource := resource.Resources{}

	// Register the REST schema
	chassis.RegisterSchema("rest", &tempresource)

	// Initialize chassis framework
	if err := chassis.Init(); err != nil {
		openlog.Fatal("Init failed." + err.Error())
		return
	}

	// Perform setup tasks (configs, migrations, DB connections)
	setup()

	// Load global configurations
	common.SecretyKey = archaius.GetString("secretkey", "token-auth")
	common.BaseURL = archaius.GetString("servicecomb.service.baseUrl", "")
	common.Language = archaius.GetString("servicecomb.service.language", "")

	// Initialize service dependencies
	services, err := getServices()
	if err != nil {
		openlog.Fatal(err.Error())
		return
	}

	// Inject services into resource handlers
	tempresource.Inject(services)

	// Start chassis server
	_ = chassis.Run()

	// Cleanup database connections on exit
	_ = database.Close()
}

// setup loads configuration, performs DB migrations and connects to the database.
func setup() {
	ServicsName = archaius.GetString("servicecomb.service.name", "auth")

	// Load YAML configuration files for the service
	if err := utils.LoadYAMLConfigs(ServicsName, "./conf"); err != nil {
		openlog.Error("add props configurations failed." + err.Error())
		return
	}

	// Perform database migration if enabled
	if archaius.GetBool("database.mariadb.migrate", false) {
		migrateCmd := archaius.GetString("database.mariadb.migration_action", "")
		openlog.Debug("MigrateCmd ", openlog.WithTags(openlog.Tags{"cmd": migrateCmd}))

		if err := database.Migrate(ServicsName, migrateCmd); err != nil {
			openlog.Fatal("Error occured while db migration" + err.Error())
			return
		}

		// Exit if migration is a rollback
		if migrateCmd == migrate.MigrateDown {
			os.Exit(1)
			return
		}
	}

	// Connect to the database
	if err := database.Connect(); err != nil {
		openlog.Fatal("Error occured while connecting to database" + err.Error())
		return
	}

	// Load error codes from config file
	if err := CheckandLoadErrors(); err != nil {
		openlog.Fatal(err.Error())
		return
	}
}
