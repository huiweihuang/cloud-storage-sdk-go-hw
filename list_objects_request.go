package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	ListObjectsRequest struct {
		conn      *Conn
		config    *Config
		bucket    string
		delimiter string
		maxKeys   string
		prefix    string
		startAfter string
	}
)

func (request *ListObjectsRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *ListObjectsRequest) setConfig(config *Config) {
	request.config = config
}

func (request *ListObjectsRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *ListObjectsRequest) SetDelimiter(delimiter string) {
	request.delimiter = delimiter
}

func (request *ListObjectsRequest) SetMaxKeys(maxKeys string) {
	request.maxKeys = maxKeys
}

func (request *ListObjectsRequest) SetPrefix(prefix string) {
	request.prefix = prefix
}

func (request *ListObjectsRequest) SetStartAfter(startAfter string) {
	request.startAfter = startAfter
}

func (request *ListObjectsRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *ListObjectsRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *ListObjectsRequest) getRequestParam() map[string]interface{} {
	params := make(map[string]interface{})
	params["delimiter"] = request.delimiter
	params["max_keys"] = request.maxKeys
	params["prefix"] = request.prefix
	params["start_after"] = request.startAfter
	return params
}

func (request *ListObjectsRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	return nil
}

func (request *ListObjectsRequest) processResponse(response *http.Response) (ListObjectsResult, error) {
	var result ListObjectsResult
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return result, errors.New(response.Status)
		}
		return result, errors.New(bodyParse.Error.Message)
	}
	_ = jsonUnmarshal(response.Body, &result)
	return result, nil
}

func (request *ListObjectsRequest) request() (ListObjectsResult, error) {
	var result ListObjectsResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "GET",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Headers: request.getHeaders(),
		Params:  request.getRequestParam(),
	}
	response, err := request.conn.Do(requestParams)
	if err != nil {
		if retryTimes > 0 {
			retryTimes--
			if !request.conn.config.RateLimit.checkLimit() {
				request.conn.config.RateLimit.incRetryTimes()
				goto HttpRetry
			}
		}
		return result, err
	}
	result, err = request.processResponse(response)
	return result, err
}
