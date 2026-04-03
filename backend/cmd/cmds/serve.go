package cmds

import (
	"plenut-backend/internal/dao"
	"plenut-backend/pkg/configs"
	"plenut-backend/pkg/logger"
	"plenut-backend/pkg/signals"
	"plenut-backend/server"

	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var cfgFile string

func svrInit() error {
	if err := configs.Load(cfgFile); err != nil {
		return errors.Wrap(err, "Couldn't load config file.")
	}

	gin.SetMode(configs.Conf.Server.RunMode)

	logger.SetupLogger(&configs.Conf.Log)

	return nil
}

var rootCmd = &cobra.Command{
	Use:   "plenut-backend",
	Short: "The Plenut Golang Backend",

	Run: func(_ *cobra.Command, _ []string) {
		if err := svrInit(); err != nil {
			log.Error("Couldn't init server.", err)
			return
		}

		engine, err := dbInit(&configs.Conf.Database)
		if err != nil {
			log.Error("Couldn't init database.", err)
			return
		}

		svr := server.NewServer(configs.Conf, engine)
		if err := svr.Serve(); err != nil {
			log.Error("Couldn't init server.", err)
			return
		}

		stopCh := signals.SetupSignalHandler()
		sd, _ := signals.NewShutdown(configs.Conf.App.ServerShutdownTimeout)
		sd.Graceful(stopCh, svr, engine)
	},
}

func Execute() error {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	return rootCmd.Execute()
}

func dbInit(dbc *configs.DatabaseConfig) (*gorm.DB, error) {
	engine, err := dao.NewDBEngine(dbc)
	if err != nil {
		return nil, err
	}

	/* dsn := fmt.Sprintf("%s://%s:%s@tcp(%s)/%s?charset=%s&parseTime=%t&loc=Local",
		dbc.DBType,
		dbc.UserName,
		dbc.Password,
		dbc.Host,
		dbc.DBName,
		dbc.Charset,
		dbc.ParseTime,
	) */

	/* migration, err := migrate.New(dbc.MigrationURL, dsn)
	if err != nil {
		log.Error("migration init error.", err)
		return nil, err
	}

	if err = migration.Up(); err != nil && err != migrate.ErrNoChange {
		log.Error("failed to run migrate up.", err)
		return engine, err
	} */

	log.Info("db migrated successfully.")
	return engine, nil
}

func init() {
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "./configs/config.yml", "config file (default is ./config.yaml)")
}
