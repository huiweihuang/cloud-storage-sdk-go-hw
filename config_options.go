package cloud_storage

type ConfigOption func(config *Config)

func SetHost(host string) ConfigOption {
	return func(c *Config) {
		c.Host = host
		c.ProxyHost = host
	}

}

func SetTimeout(timeout uint) ConfigOption {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

func SetIDC(idc string) ConfigOption {
	return func(c *Config) {
		c.IDC = idc
	}
}

func SetLogLevel(logLevel int) ConfigOption {
	return func(c *Config) {
		c.LogLevel = logLevel
	}
}

func SetHttpRetryTimes(retryTimes int) ConfigOption {
	return func(c *Config) {
		c.RateLimit.retryTimes = retryTimes
	}
}

func SetRetryTimesMax(retryTimesMax int) ConfigOption {
	return func(c *Config) {
		c.RateLimit.retryTimesMax = retryTimesMax
	}
}
