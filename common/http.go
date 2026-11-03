package common

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

var (
	client *http.Client
	once   sync.Once
)

func InitHttpClient(clientConf HttpClient) {
	once.Do(func() {
		client = &http.Client{
			Transport: &http.Transport{
				Proxy: func(*http.Request) (*url.URL, error) {
					if clientConf.Proxy == "" {
						return nil, nil
					}
					parsed, err := url.Parse(clientConf.Proxy)
					if err != nil {
						return nil, fmt.Errorf("parse http proxy %q: %w", clientConf.Proxy, err)
					}
					return parsed, nil
				},
			},
			Timeout: time.Duration(clientConf.Timeout) * time.Millisecond,
		}
	})
}

func HttpGet(url string) (resp *http.Response, err error) {
	if client == nil {
		InitHttpClient(HttpClient{Timeout: 3_000})
	}
	return client.Get(url)
}
