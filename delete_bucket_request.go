package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	DeleteBucketRequest struct {
		conn   *Conn
		config *Config
		bucket string
	}
)

func (request *DeleteBucketRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *DeleteBucketRequest) setConfig(config *Config) {
	request.config = config
}

func (request *DeleteBucketRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *DeleteBucketRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *DeleteBucketRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *DeleteBucketRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *DeleteBucketRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	return nil
}

func (request *DeleteBucketRequest) processResponse(response *http.Response) error {
	statusCode := response.StatusCode
	defer response.Body.Close()
	if statusCode != 204 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return errors.New(response.Status)
		}
		return errors.New(bodyParse.Error.Message)
	}
	return nil
}

func (request *DeleteBucketRequest) request() error {
	err := request.validator()
	if err != nil {
		return err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "DELETE",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Headers: request.getHeaders(),
		Body:    request.getRequestBody(),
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
		return err
	}
	return request.processResponse(response)
}
