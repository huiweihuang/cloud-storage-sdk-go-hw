package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	CreateSchedulingUploadRequest struct {
		conn       *Conn
		config     *Config
		bucket     string
		object     string
		contentMD5 string
		IDC   string
	}
)

func (request *CreateSchedulingUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CreateSchedulingUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CreateSchedulingUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CreateSchedulingUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CreateSchedulingUploadRequest) SetContentMD5(contentMD5 string) {
	request.contentMD5 = contentMD5
}

func (request *CreateSchedulingUploadRequest) SetIDC(IDC string) {
	request.IDC = IDC
}


func (request *CreateSchedulingUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CreateSchedulingUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	//headers["Content-Md5"] = request.contentMD5
	headers["x-tss-idc"] = request.IDC
	return headers
}

func (request *CreateSchedulingUploadRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *CreateSchedulingUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}
	return nil
}

func (request *CreateSchedulingUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["scheduling"] = ""
	return params
}

func (request *CreateSchedulingUploadRequest) processResponse(response *http.Response) (CreateSchedulingUploadResult, error) {
	var result CreateSchedulingUploadResult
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

func (request *CreateSchedulingUploadRequest) request() (CreateSchedulingUploadResult, error) {
	var result CreateSchedulingUploadResult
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
	return request.processResponse(response)
}
