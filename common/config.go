package common

import (
	"errors"
	"fmt"
	"github.com/fantasticmao/csv-to-ical/log"
	"gopkg.in/yaml.v3"
	"net/url"
	"os"
)

type Config struct {
	BindAddress  string                 `yaml:"bind-address"`
	HttpClient   HttpClient             `yaml:"http-client"`
	CsvProviders map[string]CsvProvider `yaml:"csv-providers"`
}

type HttpClient struct {
	Timeout int    `yaml:"timeout"`
	Proxy   string `yaml:"proxy"`
}

type CsvProvider struct {
	File     string `yaml:"file"`
	Url      string `yaml:"url"`
	Language string `yaml:"language"`
	RecurCnt int    `yaml:"recurCnt"`
	BackCnt  int    `yaml:"backCnt"`
}

func (provider *CsvProvider) UnmarshalYAML(value *yaml.Node) error {
	type rawCsvProvider CsvProvider
	raw := rawCsvProvider{
		Language: string(En),
		RecurCnt: 3,
		BackCnt:  1,
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	*provider = CsvProvider(raw)
	return nil
}

func (cfg *Config) validate() error {
	if err := validateProxy(cfg.HttpClient.Proxy); err != nil {
		return err
	}
	for key, val := range cfg.CsvProviders {
		if val.File == "" && val.Url == "" {
			return fmt.Errorf("file and url fields in key: '%v' cannot both be empty", key)
		}
		if _, err := ParseLanguage(val.Language); err != nil {
			return fmt.Errorf("language in key %q: %w", key, err)
		}
		if val.RecurCnt < 0 {
			return fmt.Errorf("recurCnt in key: '%v' cannot be negative", key)
		} else if val.RecurCnt > 5 {
			return fmt.Errorf("recurCnt in key: '%v' cannot be greater than 5", key)
		}
		if val.BackCnt < 0 {
			return fmt.Errorf("backCnt in key: '%v' cannot be negative", key)
		} else if val.BackCnt > 3 {
			return fmt.Errorf("backCnt in key: '%v' cannot be greater than 3", key)
		}
	}
	return nil
}

func validateProxy(proxy string) error {
	if proxy == "" {
		return nil
	}
	parsed, err := url.Parse(proxy)
	if err != nil {
		return fmt.Errorf("parse http proxy %q: %w", proxy, err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("parse http proxy %q: scheme and host are required", proxy)
	}
	return nil
}

func ParseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Info("config file: '%v' does not exist, falling back to default settings", path)
			data = []byte("")
		} else {
			return nil, fmt.Errorf("read config %q: %w", path, err)
		}
	}

	config := &Config{
		BindAddress: "0.0.0.0:7788",
		HttpClient: HttpClient{
			Timeout: 3_000,
		},
	}

	if err = yaml.Unmarshal(data, config); err != nil {
		return nil, fmt.Errorf("unmarshal config %q: %w", path, err)
	}
	if err = config.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	InitHttpClient(config.HttpClient)
	return config, nil
}
