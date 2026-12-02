package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	CreateBucketRequest struct {
		conn   *Conn
		config *Config
		bucket string
		acl    string
	}
)

func (request *CreateBucketRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CreateBucketRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CreateBucketRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CreateBucketRequest) SetAcl(acl string) {
	request.acl = acl
}

func (request *CreateBucketRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *CreateBucketRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	headers["x-tss-acl"] = request.acl
	return headers
}

func (request *CreateBucketRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *CreateBucketRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.acl == "" {
		return errors.New("acl can not be empty")

	}
	return nil
}

func (request *CreateBucketRequest) processResponse(response *http.Response) error {
	statusCode := response.StatusCode
	defer response.Body.Close()
	if statusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return errors.New(response.Status)
		}
		return errors.New(bodyParse.Error.Message)
	}
	return nil
}

func (request *CreateBucketRequest) request() error {
	err := request.validator()
	if err != nil {
		return err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "PUT",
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
