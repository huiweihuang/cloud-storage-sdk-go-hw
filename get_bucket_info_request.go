package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	GetBucketInfoRequest struct {
		conn   *Conn
		config *Config
		bucket string
	}
)

func (request *GetBucketInfoRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *GetBucketInfoRequest) setConfig(config *Config) {
	request.config = config
}

func (request *GetBucketInfoRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *GetBucketInfoRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *GetBucketInfoRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *GetBucketInfoRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *GetBucketInfoRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	return nil
}

func (request *GetBucketInfoRequest) processResponse(response *http.Response) (GetBucketInfoResult, error) {
	var result GetBucketInfoResult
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

func (request *GetBucketInfoRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["info"] = ""
	return params
}

func (request *GetBucketInfoRequest) request() (GetBucketInfoResult, error) {
	var result GetBucketInfoResult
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
		Body:    request.getRequestBody(),
		Params:  request.getRequestParams(),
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
