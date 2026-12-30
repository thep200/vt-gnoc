package config

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

const (
	_backupPathYamlFile  = "."
	_defaultFileType     = "yaml"
	_defaultFilename     = "default"
	_defaultPathYamlFile = "config/yaml"
)

type fileConfig struct {
	path string
	name string
	ext  string
}

func (f fileConfig) fullPath() string {
	return fmt.Sprintf("%s/%s.%s", f.path, f.name, f.ext)
}

type ViperLoader struct{}

var _ Loader = (*ViperLoader)(nil)

func (v *ViperLoader) Load(_ context.Context) (*Config, error) {
	cfgFile, err := v.getFileConfig()
	if err != nil {
		return nil, err
	}

	viper.AddConfigPath(cfgFile.path)
	viper.SetConfigName(cfgFile.name)
	viper.SetConfigType(cfgFile.ext)

	for key, env := range secretsMap {
		viper.BindEnv(key, env)
	}

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	c := &Config{}
	if err := viper.Unmarshal(c); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return c, nil
}

func (*ViperLoader) getFileConfig() (*fileConfig, error) {
	filename := getMode()

	varients := []fileConfig{
		{path: _defaultPathYamlFile, name: filename, ext: _defaultFileType},
		{path: _backupPathYamlFile, name: filename, ext: _defaultFileType},
		{path: _defaultPathYamlFile, name: _defaultFilename, ext: _defaultFileType},
		{path: _backupPathYamlFile, name: _defaultFilename, ext: _defaultFileType},
	}

	for _, v := range varients {
		if _, err := os.Stat(v.fullPath()); err == nil {
			return &v, nil
		}
	}

	return nil, fmt.Errorf("no config file found for mode %s", filename)
}
