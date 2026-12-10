package request

import (
	"net/http"
	"net/url"
	"time"

	"golang.org/x/sys/windows/registry"
)

func NewHttpClient() (*http.Client, error) {
	proxyURL, err := getSystemProxy()
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	return &http.Client{
		Transport: transport,
		Timeout:   20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func getSystemProxy() (*url.URL, error) {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return nil, err
	}
	defer key.Close()

	proxyEnable, _, err := key.GetIntegerValue("ProxyEnable")
	if err != nil {
		return nil, err
	}

	if proxyEnable == 1 {
		proxyServer, _, err := key.GetStringValue("ProxyServer")
		if err != nil {
			return nil, err
		}
		if proxyServer != "" {
			proxyURL, err := url.Parse("http://" + proxyServer)
			if err != nil {
				return nil, err
			}
			return proxyURL, nil
		}
	}

	return nil, nil
}
