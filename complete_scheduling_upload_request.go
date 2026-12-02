package cloud_storage

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strings"
)

type (
	CompleteSchedulingUploadRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		uploadId string
		body     map[string]interface{}
		callback Callback
	}
)

func (request *CompleteSchedulingUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CompleteSchedulingUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CompleteSchedulingUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CompleteSchedulingUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CompleteSchedulingUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *CompleteSchedulingUploadRequest) SetBody(body map[string]interface{}) {
	request.body = body
}

func (request *CompleteSchedulingUploadRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *CompleteSchedulingUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CompleteSchedulingUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	headers["Content-Type"] = "application/json"
	if request.callback.CallbackUrl != "" {
		callbackBytes, _ := json.Marshal(request.callback)
		headers["x-tss-callback"] = base64.StdEncoding.EncodeToString(callbackBytes)
	}
	return headers
}

func (request *CompleteSchedulingUploadRequest) getBody() io.ReadCloser {

	bodyByte, _ := json.Marshal(request.body)
	return ioutil.NopCloser(strings.NewReader(string(bodyByte)))

}

func (request *CompleteSchedulingUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}
	return nil
}

func (request *CompleteSchedulingUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["scheduling"] = ""
	params["upload_id"] = request.uploadId
	return params
}

func (request *CompleteSchedulingUploadRequest) processResponse(response *http.Response) (CompleteSchedulingUploadResult, error) {
	var result CompleteSchedulingUploadResult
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

func (request *CompleteSchedulingUploadRequest) request() (CompleteSchedulingUploadResult, error) {
	var result CompleteSchedulingUploadResult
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
		Headers: request.getHeaders(),
		Params:  request.getRequestParams(),
		Uri:     request.getRequestUri(),
		Body:    request.getBody(),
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
