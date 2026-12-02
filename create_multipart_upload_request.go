package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	CreateMultipartUploadRequest struct {
		conn       *Conn
		config     *Config
		bucket     string
		object     string
	}
)

func (request *CreateMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CreateMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CreateMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CreateMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CreateMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CreateMultipartUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}
	return nil
}

func (request *CreateMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["uploads"] = ""
	return params
}

func (request *CreateMultipartUploadRequest) processResponse(response *http.Response) (CreateMultipartUploadResult, error) {
	var result CreateMultipartUploadResult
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

func (request *CreateMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *CreateMultipartUploadRequest) request() (CreateMultipartUploadResult, error) {
	var result CreateMultipartUploadResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "POST",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Params:  request.getRequestParams(),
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
		return result, err
	}
	return request.processResponse(response)
}
