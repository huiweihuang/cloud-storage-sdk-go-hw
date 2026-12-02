package cloud_storage

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"time"
)

// Define the level of the output log
const (
	LogOff = iota
	Error
	Warn
	Info
	Debug
)

// LogTag Tag for each level of log
var LogTag = []string{"[error]", "[warn]", "[info]", "[debug]"}

// HTTPTimeout defines HTTP timeout.
type HTTPTimeout struct {
	ConnectTimeout   time.Duration
	ReadWriteTimeout time.Duration
	HeaderTimeout    time.Duration
	LongTimeout      time.Duration
	IdleConnTimeout  time.Duration
}

// HTTPMaxConns defines max idle connections and max idle connections per host
type HTTPMaxConns struct {
	MaxIdleConns        int
	MaxIdleConnsPerHost int
}

// Config defines oss configuration
type Config struct {
	Host                string       // OSS endpoint
	AccessKeyID         string       // AccessId
	AccessKeySecret     string       // AccessKey
	Timeout             uint         // Timeout in seconds. By default it's 60.
	HTTPTimeout         HTTPTimeout  // HTTP timeout
	HTTPMaxConns        HTTPMaxConns // Http max connections
	LogLevel            int          // Log level
	Logger              *log.Logger  // For write log
	Scheme              string
	SignatureHeader     string
	ProxyHost           string
	IDC                 string
	MaxRetryTimesGlobal int
	RateLimit           *RateLimit
}

// WriteLog output log function
func (config *Config) WriteLog(LogLevel int, format string, a ...interface{}) {
	if config.LogLevel < LogLevel || config.Logger == nil {
		return
	}

	var logBuffer bytes.Buffer
	logBuffer.WriteString(LogTag[LogLevel-1])
	logBuffer.WriteString(fmt.Sprintf(format, a...))
	config.Logger.Printf("%s", logBuffer.String())
}

// getDefaultOssConfig gets the default configuration.
func getDefaultConfig() *Config {
	config := Config{}

	config.Host = "upload.example.com"
	config.ProxyHost = "upload.example.com"
	config.Scheme = "http://"
	config.AccessKeyID = ""
	config.AccessKeySecret = ""
	config.Timeout = 60                                    // Seconds
	config.HTTPTimeout.ConnectTimeout = time.Second * 30   // 30s
	config.HTTPTimeout.ReadWriteTimeout = time.Second * 60 // 60s
	config.HTTPTimeout.HeaderTimeout = time.Second * 60    // 60s
	config.HTTPTimeout.LongTimeout = time.Second * 300     // 300s
	config.HTTPTimeout.IdleConnTimeout = time.Second * 50  // 50s
	config.HTTPMaxConns.MaxIdleConns = 100
	config.HTTPMaxConns.MaxIdleConnsPerHost = 100
	config.LogLevel = LogOff
	config.Logger = log.New(os.Stdout, "", log.LstdFlags)
	config.SignatureHeader = "TSS1-HMAC-SHA1"
	config.IDC = IDC_OTHER
	config.MaxRetryTimesGlobal = 30
	config.RateLimit = &RateLimit{
		retryTimesMax:  15,
		retryLastTime:  time.Now(),
		retryTimes:     0,
		httpRetryTimes: 3,
	}
	return &config
}
