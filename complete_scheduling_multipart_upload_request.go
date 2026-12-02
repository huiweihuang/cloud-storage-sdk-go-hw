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
	CompleteSchedulingMultipartUploadRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		uploadId string
		body     []SchedulingUploadPartResult
		callback Callback
	}
)

func (request *CompleteSchedulingMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CompleteSchedulingMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CompleteSchedulingMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CompleteSchedulingMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CompleteSchedulingMultipartUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}
func (request *CompleteSchedulingMultipartUploadRequest) SetBody(body []SchedulingUploadPartResult) {
	request.body = body
}

func (request *CompleteSchedulingMultipartUploadRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *CompleteSchedulingMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CompleteSchedulingMultipartUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if request.uploadId == "" {
		return errors.New("uploadId can not be empty")
	}

	if len(request.body) == 0 {
		return errors.New("body can not be empty")
	}

	return nil
}

func (request *CompleteSchedulingMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["upload_id"] = request.uploadId
	params["scheduling_uploads"] = ""

	return params
}

func (request *CompleteSchedulingMultipartUploadRequest) getBody() io.ReadCloser {

	bodyByte, err := json.Marshal(request.body)
	if err != nil {
		return nil
	}
	return ioutil.NopCloser(strings.NewReader(string(bodyByte)))

}

func (request *CompleteSchedulingMultipartUploadRequest) processResponse(response *http.Response) (CompleteSchedulingMultipartUploadResult, error) {
	var result CompleteSchedulingMultipartUploadResult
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

func (request *CompleteSchedulingMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	if request.callback.CallbackUrl != "" {
		callbackBytes, _ := json.Marshal(request.callback)
		headers["x-tss-callback"] = base64.StdEncoding.EncodeToString(callbackBytes)
	}
	return headers
}

func (request *CompleteSchedulingMultipartUploadRequest) request() (CompleteSchedulingMultipartUploadResult, error) {
	var result CompleteSchedulingMultipartUploadResult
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
