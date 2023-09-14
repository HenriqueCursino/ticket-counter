package env

import (
	"log"
	"os"
	"strings"
	"ticket-counter/support/utils"
	"ticket-counter/support/validator"

	"github.com/spf13/viper"
)

func init() {
	viper.AutomaticEnv()
	viper.SetConfigFile(".env")
	err := viper.ReadInConfig()
	if err != nil {
		log.Printf("[WARN]: .env not loaded due error: %s", err)
	}
	keys := utils.Map(os.Environ(), utils.NewTransformer(func(v string) string {
		return strings.Split(v, "=")[0]
	}))

	errBind := viper.BindEnv(keys...)
	if errBind != nil {
		log.Printf("error binding env vars: %s", errBind.Error())
		return
	}

}

func Load(value any) error {
	if err := viper.Unmarshal(value); err != nil {
		return err
	}
	return validator.Validate(value)
}
