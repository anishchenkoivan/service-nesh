package proxy

import (
	"bytes"
	_ "embed"
	"fmt"
	"net/url"
	"strings"
	"text/template"

	"sidecart/config"
	"sidecart/internal/api"
)

//go:embed nginx.conf.tmpl
var nginxConfTemplate string

var nginxConfTmpl = template.Must(template.New("nginx.conf").Parse(nginxConfTemplate))

type viewModel struct {
	OutboundPort string
	InboundPort  string
	AppPort      string
	TLS          bool
	Upstreams    []upstream
}

type upstream struct {
	Name     string
	Servers  []upstreamServer
	Prefixes []string
}

type upstreamServer struct {
	Host string
	Port string
}

func buildModel(appConfig *config.ApplicationConfig, cfg api.SidecartConfig) (*viewModel, error) {
	model := &viewModel{
		OutboundPort: appConfig.OutboundPort,
		InboundPort:  appConfig.InboundPort,
		AppPort:      appConfig.AppPort,
	}

	for _, service := range cfg.Outbound {
		u := upstream{Name: service.ServiceName}
		seenPrefixes := make(map[string]bool)

		for _, instance := range service.Instances {
			parsed, err := url.Parse(instance.Path)
			if err != nil {
				return nil, fmt.Errorf("parse path %q of service %q: %w", instance.Path, service.ServiceName, err)
			}
			if parsed.Hostname() == "" {
				return nil, fmt.Errorf("path %q of service %q has no host", instance.Path, service.ServiceName)
			}

			u.Servers = append(u.Servers, upstreamServer{Host: parsed.Hostname(), Port: instance.Port})

			prefix := strings.TrimSuffix(parsed.Path, "/")
			if prefix == "" {
				prefix = "/" + service.ServiceName
			}
			if !seenPrefixes[prefix] {
				seenPrefixes[prefix] = true
				u.Prefixes = append(u.Prefixes, prefix)
			}
		}

		model.Upstreams = append(model.Upstreams, u)
	}

	return model, nil
}

func render(model *viewModel) ([]byte, error) {
	var buf bytes.Buffer
	if err := nginxConfTmpl.Execute(&buf, model); err != nil {
		return nil, fmt.Errorf("render nginx config: %w", err)
	}
	return buf.Bytes(), nil
}
