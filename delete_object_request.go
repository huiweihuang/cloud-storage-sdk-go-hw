package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	DeleteObjectRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
	}
)

func (request *DeleteObjectRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *DeleteObjectRequest) setConfig(config *Config) {
	request.config = config
}

func (request *DeleteObjectRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *DeleteObjectRequest) SetObject(object string) {
	request.object = object
}

func (request *DeleteObjectRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *DeleteObjectRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *DeleteObjectRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *DeleteObjectRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	return nil
}

func (request *DeleteObjectRequest) processResponse(response *http.Response) error {
	defer response.Body.Close()
	if response.StatusCode != 204 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return errors.New(response.Status)
		}
		return errors.New(bodyParse.Error.Message)
	}
	return nil
}

func (request *DeleteObjectRequest) request() error {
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
