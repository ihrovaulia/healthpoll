package main

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Endpoint struct {
	Name   string
	URL    string
	Method string
	Expect int
}

type Config struct {
	Endpoints []Endpoint
}

func LoadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()
	return parseConfig(file)
}

func parseConfig(r io.Reader) (Config, error) {
	scanner := bufio.NewScanner(r)
	var cfg Config
	current := -1
	seen := map[string]bool{}
	lineNo := 0

	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return cfg, fmt.Errorf("line %d: malformed section", lineNo)
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return cfg, fmt.Errorf("line %d: empty section", lineNo)
			}
			if seen[name] {
				return cfg, fmt.Errorf("line %d: duplicate section %q", lineNo, name)
			}
			seen[name] = true
			cfg.Endpoints = append(cfg.Endpoints, Endpoint{Name: name, Method: "GET", Expect: 200})
			current = len(cfg.Endpoints) - 1
			continue
		}
		if current < 0 {
			return cfg, fmt.Errorf("line %d: key outside section", lineNo)
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return cfg, fmt.Errorf("line %d: expected key=value", lineNo)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		ep := &cfg.Endpoints[current]
		switch key {
		case "url":
			ep.URL = value
		case "method":
			ep.Method = strings.ToUpper(value)
		case "expect":
			n, err := strconv.Atoi(value)
			if err != nil {
				return cfg, fmt.Errorf("line %d: bad expect value", lineNo)
			}
			ep.Expect = n
		default:
			return cfg, fmt.Errorf("line %d: unknown key %q", lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return cfg, err
	}
	if len(cfg.Endpoints) == 0 {
		return cfg, fmt.Errorf("no endpoints configured")
	}
	for _, ep := range cfg.Endpoints {
		if ep.URL == "" {
			return cfg, fmt.Errorf("endpoint %q has no url", ep.Name)
		}
		parsed, err := url.Parse(ep.URL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return cfg, fmt.Errorf("endpoint %q has invalid url", ep.Name)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return cfg, fmt.Errorf("endpoint %q must use http or https", ep.Name)
		}
		if ep.Expect < 100 || ep.Expect > 599 {
			return cfg, fmt.Errorf("endpoint %q has invalid expect code", ep.Name)
		}
	}
	return cfg, nil
}
