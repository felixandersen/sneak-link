package config

import (
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ServiceType struct {
	Name                 string
	SharePaths           []string
	ValidateMethod       string
	TextForValidShare  []string // text to look for in response body indicating invalid share (for "text" method)
	FullAccessAfterKnock bool // true: set cookie for full app access, false: direct proxy without session
	ValidStatuses        []int // status codes that mean a valid share; empty means 200 only
}

var SupportedServices = map[string]ServiceType{
	"seafile": {Name: "seafile", 
				SharePaths: []string{"/f/", "/d/", "/u/d/"}, 
				ValidateMethod: "text",
				TextForValidShare: []string{"window.shared", "login-form", "share-passwd-form"},
				FullAccessAfterKnock: true},
	"nextcloud": {Name: "nextcloud", SharePaths: []string{"/s/"}, ValidateMethod: "head", FullAccessAfterKnock: true},
	"immich":    {Name: "immich", SharePaths: []string{"/share/"}, ValidateMethod: "immichApi", FullAccessAfterKnock: true},
	"paperless": {Name: "paperless", SharePaths: []string{"/share/"}, ValidateMethod: "head", FullAccessAfterKnock: false},
	"photoprism": {Name: "photoprism", SharePaths: []string{"/s/"}, ValidateMethod: "get", FullAccessAfterKnock: true},
}

type ServiceConfig struct {
	Type   string
	URL    string
	Domain string
}

type Config struct {
	Services          map[string]*ServiceConfig // key = request hostname
	ListenPort        string
	MetricsPort       string
	DashboardPort     string
	DatabasePath      string
	CookieMaxAge      time.Duration
	RateLimitRequests int
	RateLimitWindow   time.Duration
	LogLevel          string
	SigningKey        []byte
	MetricsRetentionDays int
}

func Load() (*Config, error) {
	services := make(map[string]*ServiceConfig)

	// Check for seafile
	if seafileURL := os.Getenv("SEAFILE_URL"); seafileURL != "" {
		config, err := parseServiceConfig("seafile", seafileURL)
		if err != nil {
			return nil, fmt.Errorf("invalid SEAFILE_URL: %v", err)
		}

		if err := addService(services, config); err != nil {

			return nil, err

		}
	}

	// Check for NextCloud
	if nextcloudURL := os.Getenv("NEXTCLOUD_URL"); nextcloudURL != "" {
		config, err := parseServiceConfig("nextcloud", nextcloudURL)
		if err != nil {
			return nil, fmt.Errorf("invalid NEXTCLOUD_URL: %v", err)
		}
		if err := addService(services, config); err != nil {
			return nil, err
		}
	}

	// Check for Immich
	if immichURL := os.Getenv("IMMICH_URL"); immichURL != "" {
		config, err := parseServiceConfig("immich", immichURL)
		if err != nil {
			return nil, fmt.Errorf("invalid IMMICH_URL: %v", err)
		}
		if err := addService(services, config); err != nil {
			return nil, err
		}
	}

	// Check for Paperless-ngx
	if paperlessURL := os.Getenv("PAPERLESS_URL"); paperlessURL != "" {
		config, err := parseServiceConfig("paperless", paperlessURL)
		if err != nil {
			return nil, fmt.Errorf("invalid PAPERLESS_URL: %v", err)
		}
		if err := addService(services, config); err != nil {
			return nil, err
		}
	}

	// Check for Photoprism
	if photoprismURL := os.Getenv("PHOTOPRISM_URL"); photoprismURL != "" {
		config, err := parseServiceConfig("photoprism", photoprismURL)
		if err != nil {
			return nil, fmt.Errorf("invalid PHOTOPRISM_URL: %v", err)
		}
		if err := addService(services, config); err != nil {
			return nil, err
		}
	}

	if err := loadCustomServices(services); err != nil {
		return nil, err
	}

	if len(services) == 0 {
		return nil, fmt.Errorf("at least one service URL must be configured (NEXTCLOUD_URL, IMMICH_URL, PAPERLESS_URL, SEAFILE_URL, PHOTOPRISM_URL, or CUSTOM_<NAME>_URL)")
	}

	signingKey := os.Getenv("SIGNING_KEY")
	if signingKey == "" {
		return nil, fmt.Errorf("SIGNING_KEY environment variable is required")
	}

	// Optional environment variables with defaults
	listenPort := getEnvWithDefault("LISTEN_PORT", "8080")
	metricsPort := getEnvWithDefault("METRICS_PORT", "9090")
	dashboardPort := getEnvWithDefault("DASHBOARD_PORT", "3000")
	databasePath := getEnvWithDefault("DB_PATH", "/data/sneak-link.db")
	
	cookieMaxAgeStr := getEnvWithDefault("COOKIE_MAX_AGE", "86400") // 24 hours
	cookieMaxAge, err := strconv.Atoi(cookieMaxAgeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid COOKIE_MAX_AGE: %v", err)
	}

	rateLimitRequestsStr := getEnvWithDefault("RATE_LIMIT_REQUESTS", "10")
	rateLimitRequests, err := strconv.Atoi(rateLimitRequestsStr)
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_REQUESTS: %v", err)
	}

	rateLimitWindowStr := getEnvWithDefault("RATE_LIMIT_WINDOW", "300") // 5 minutes
	rateLimitWindow, err := strconv.Atoi(rateLimitWindowStr)
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_WINDOW: %v", err)
	}

	metricsRetentionStr := getEnvWithDefault("METRICS_RETENTION_DAYS", "30")
	metricsRetention, err := strconv.Atoi(metricsRetentionStr)
	if err != nil {
		return nil, fmt.Errorf("invalid METRICS_RETENTION_DAYS: %v", err)
	}

	logLevel := getEnvWithDefault("LOG_LEVEL", "info")

	return &Config{
		Services:             services,
		ListenPort:           listenPort,
		MetricsPort:          metricsPort,
		DashboardPort:        dashboardPort,
		DatabasePath:         databasePath,
		CookieMaxAge:         time.Duration(cookieMaxAge) * time.Second,
		RateLimitRequests:    rateLimitRequests,
		RateLimitWindow:      time.Duration(rateLimitWindow) * time.Second,
		LogLevel:             logLevel,
		SigningKey:           []byte(signingKey),
		MetricsRetentionDays: metricsRetention,
	}, nil
}

func parseServiceConfig(serviceType, serviceURL string) (*ServiceConfig, error) {
	parsedURL, err := url.Parse(serviceURL)
	if err != nil {
		return nil, err
	}

	return &ServiceConfig{
		Type:   serviceType,
		URL:    serviceURL,
		Domain: parsedURL.Hostname(),
	}, nil
}

// addService registers a service under its hostname, refusing duplicates:
// requests are routed by Host header, so two services can't share one.
func addService(services map[string]*ServiceConfig, config *ServiceConfig) error {
	if config.Domain == "" {
		return fmt.Errorf("service %s: URL has no hostname", config.Type)
	}
	if existing, ok := services[config.Domain]; ok {
		return fmt.Errorf("services %s and %s both use hostname %s", existing.Type, config.Type, config.Domain)
	}
	services[config.Domain] = config
	return nil
}

var customEnvPattern = regexp.MustCompile(`^CUSTOM_([A-Z0-9]+)_([A-Z_]+)$`)

var customKeys = map[string]bool{
	"URL":                     true,
	"SHARE_PATHS":             true,
	"VALIDATE_METHOD":         true,
	"VALID_STATUSES":          true,
	"FULL_ACCESS_AFTER_KNOCK": true,
	"TEXT_FOR_VALID_SHARE":    true,
}

// loadCustomServices reads any number of services defined as groups of
// CUSTOM_<NAME>_<KEY> environment variables and registers each one in
// SupportedServices under the lowercased name. It runs once at startup,
// before any server goroutine reads SupportedServices.
func loadCustomServices(services map[string]*ServiceConfig) error {
	groups := make(map[string]map[string]string)
	for _, kv := range os.Environ() {
		key, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(key, "CUSTOM_") {
			continue
		}
		m := customEnvPattern.FindStringSubmatch(key)
		if m == nil || !customKeys[m[2]] {
			return fmt.Errorf("%s: unrecognized variable; expected CUSTOM_<NAME>_<KEY> with NAME in [A-Z0-9] and KEY one of URL, SHARE_PATHS, VALIDATE_METHOD, VALID_STATUSES, FULL_ACCESS_AFTER_KNOCK, TEXT_FOR_VALID_SHARE", key)
		}
		if groups[m[1]] == nil {
			groups[m[1]] = make(map[string]string)
		}
		groups[m[1]][m[2]] = value
	}

	names := make([]string, 0, len(groups))
	for name := range groups {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		vars := groups[name]
		prefix := "CUSTOM_" + name + "_"
		typeName := strings.ToLower(name)

		if vars["URL"] == "" {
			return fmt.Errorf("%sURL is required when other %s* variables are set", prefix, prefix)
		}
		if _, exists := SupportedServices[typeName]; exists {
			return fmt.Errorf("%sURL: name %q is already used by a built-in service", prefix, typeName)
		}

		sharePaths := splitList(vars["SHARE_PATHS"])
		if len(sharePaths) == 0 {
			return fmt.Errorf("%sSHARE_PATHS is required", prefix)
		}
		for _, p := range sharePaths {
			if !strings.HasPrefix(p, "/") {
				return fmt.Errorf("%sSHARE_PATHS: %q must start with /", prefix, p)
			}
		}

		method := vars["VALIDATE_METHOD"]
		if method == "" {
			method = "status"
		}
		switch method {
		case "status", "head", "get", "text":
		default:
			return fmt.Errorf("%sVALIDATE_METHOD: %q is not one of status, head, get, text", prefix, method)
		}

		var statuses []int
		for _, s := range splitList(vars["VALID_STATUSES"]) {
			code, err := strconv.Atoi(s)
			if err != nil || code < 100 || code > 599 {
				return fmt.Errorf("%sVALID_STATUSES: %q is not an HTTP status code", prefix, s)
			}
			statuses = append(statuses, code)
		}

		texts := splitList(vars["TEXT_FOR_VALID_SHARE"])
		if method == "text" && len(texts) == 0 {
			return fmt.Errorf("%sTEXT_FOR_VALID_SHARE is required when VALIDATE_METHOD is text", prefix)
		}

		fullAccess := true
		if v := vars["FULL_ACCESS_AFTER_KNOCK"]; v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("%sFULL_ACCESS_AFTER_KNOCK: %q is not a boolean", prefix, v)
			}
			fullAccess = b
		}

		config, err := parseServiceConfig(typeName, vars["URL"])
		if err != nil {
			return fmt.Errorf("invalid %sURL: %v", prefix, err)
		}
		if err := addService(services, config); err != nil {
			return err
		}

		SupportedServices[typeName] = ServiceType{
			Name:                 typeName,
			SharePaths:           sharePaths,
			ValidateMethod:       method,
			TextForValidShare:    texts,
			FullAccessAfterKnock: fullAccess,
			ValidStatuses:        statuses,
		}
	}
	return nil
}

// splitList splits a comma-separated value, trimming spaces and dropping empties.
func splitList(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
