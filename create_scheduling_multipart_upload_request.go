package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
)

type (
	CreateSchedulingMultipartUploadRequest struct {
		conn   *Conn
		config *Config
		bucket string
		object string
		IDC    string
	}
)

func (request *CreateSchedulingMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CreateSchedulingMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CreateSchedulingMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CreateSchedulingMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CreateSchedulingMultipartUploadRequest) SetIDC(IDC string) {
	request.IDC = IDC
}

func (request *CreateSchedulingMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CreateSchedulingMultipartUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}
	return nil
}

func (request *CreateSchedulingMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["scheduling_uploads"] = ""
	return params
}

func (request *CreateSchedulingMultipartUploadRequest) processResponse(response *http.Response) (CreateSchedulingMultipartUploadResult, error) {
	var result CreateSchedulingMultipartUploadResult
	defer response.Body.Close()
	statusCode := response.StatusCode
	if statusCode != 200 {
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

func (request *CreateSchedulingMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	headers["x-tss-idc"] = request.IDC
	return headers
}

func (request *CreateSchedulingMultipartUploadRequest) request() (CreateSchedulingMultipartUploadResult, error) {
	var result CreateSchedulingMultipartUploadResult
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
