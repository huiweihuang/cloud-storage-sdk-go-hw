package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	AbortMultipartUploadRequest struct {
		conn   *Conn
		config *Config
		bucket string
		object string
		uploadId string
	}
)

func (request *AbortMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *AbortMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *AbortMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *AbortMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *AbortMultipartUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *AbortMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *AbortMultipartUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if request.uploadId == "" {
		return errors.New("uploadId can not be empty")
	}

	return nil
}

func (request *AbortMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["upload_id"] = request.uploadId
	return params
}

func (request *AbortMultipartUploadRequest) processResponse(response *http.Response) error {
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

func (request *AbortMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *AbortMultipartUploadRequest) request() error {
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
		return err
	}
	return request.processResponse(response)
}
