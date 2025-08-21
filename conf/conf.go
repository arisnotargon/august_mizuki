package conf

import (
	"fmt"
	"github.com/go-viper/mapstructure/v2"
	"os"
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

type Config struct {
	SuperUserName     string `json:"super_user_name"`
	SuperUserPassword string `json:"super_user_password"`
	AdminPort         int    `json:"admin_port"`
	WebdavPort        int    `json:"webdav_port"`
	EnableWebShell    bool   `json:"enable_web_shell"`
}

var DefaultConfig = Config{
	SuperUserName:     "admin",
	SuperUserPassword: "admin",
	AdminPort:         8080,
	WebdavPort:        8081,
	EnableWebShell:    false,
}

func isStruct(v interface{}) bool {
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.Struct
}
func isDecodable(v interface{}) bool {
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.Struct || typ.Kind() == reflect.Map
}
func isArrayOfStruct(v interface{}) bool {
	typ := reflect.TypeOf(v)
	if typ.Kind() == reflect.Slice {
		typ = typ.Elem()
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}
		return typ.Kind() == reflect.Struct
	}
	return false
}

func decode(in interface{}) (_ interface{}, err error) {
	if isStruct(in) {
		out := map[string]interface{}{}
		if err = mapstructure.Decode(in, &out); err != nil {
			return nil, err
		}
		for k, v := range out {
			if isDecodable(v) {
				if out[k], err = decode(v); err != nil {
					return nil, err
				}
			}
		}
		return out, nil
	} else if isArrayOfStruct(in) {
		val := reflect.ValueOf(in)
		out := make([]interface{}, val.Len())
		for i := 0; i < val.Len(); i++ {
			if out[i], err = decode(val.Index(i).Interface()); err != nil {
				return nil, err
			}
		}
		return out, nil
	} else if m, ok := in.(map[string]interface{}); ok {
		for k, v := range m {
			if m[k], err = decode(v); err != nil {
				return nil, err
			}
		}
		return m, nil
	}
	return in, nil
}

func ReadConfig(configFile string) (*Config, error) {
	var Viper = viper.New()
	defCfg, err := decode(DefaultConfig)
	if err != nil {
		panic(err)
	}
	mcfg, ok := defCfg.(map[string]interface{})
	if !ok {
		panic("only support struct config")
	}
	for k, v := range mcfg {
		Viper.SetDefault(k, v)
	}

	var cfg Config
	if configFile != "" {
		fmt.Println("read service config from: " + configFile)
		f, err := os.Open(configFile)
		if err != nil {
			return &cfg, err
		}
		defer f.Close()
		err = Viper.MergeConfig(f)
		if err != nil {
			return &cfg, fmt.Errorf("failed to read config file %s: %w", configFile, err)
		}
	} else {
		fmt.Println("use default config")
	}

	if err := Viper.Unmarshal(&cfg); err != nil {
		return &cfg, err
	}
	return &cfg, nil
}

func checkConfig(cfg Config, v *viper.Viper) error {
	return validator.New().Struct(&cfg)
}
