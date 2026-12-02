package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	AbortSchedulingMultipartUploadRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		uploadId string
	}
)

func (request *AbortSchedulingMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *AbortSchedulingMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *AbortSchedulingMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *AbortSchedulingMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *AbortSchedulingMultipartUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *AbortSchedulingMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *AbortSchedulingMultipartUploadRequest) validator() error {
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

func (request *AbortSchedulingMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["upload_id"] = request.uploadId
	params["scheduling_uploads"] = ""
	return params
}

func (request *AbortSchedulingMultipartUploadRequest) processResponse(response *http.Response) error {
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

func (request *AbortSchedulingMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *AbortSchedulingMultipartUploadRequest) request() error {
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
