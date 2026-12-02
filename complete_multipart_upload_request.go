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
	CompleteMultipartUploadRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		uploadId string
		body     []UploadPartResult
		callback Callback
	}
)

func (request *CompleteMultipartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CompleteMultipartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CompleteMultipartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CompleteMultipartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CompleteMultipartUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}
func (request *CompleteMultipartUploadRequest) SetBody(body []UploadPartResult) {
	request.body = body
}

func (request *CompleteMultipartUploadRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *CompleteMultipartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CompleteMultipartUploadRequest) validator() error {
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

func (request *CompleteMultipartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["upload_id"] = request.uploadId
	return params
}

func (request *CompleteMultipartUploadRequest) getBody() io.ReadCloser {

	bodyByte, _ := json.Marshal(request.body)
	return ioutil.NopCloser(strings.NewReader(string(bodyByte)))

}

func (request *CompleteMultipartUploadRequest) processResponse(response *http.Response) (CompleteMultipartUploadResult, error) {
	var result CompleteMultipartUploadResult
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

func (request *CompleteMultipartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	if request.callback.CallbackUrl != "" {
		callbackBytes, _ := json.Marshal(request.callback)
		headers["x-tss-callback"] = base64.StdEncoding.EncodeToString(callbackBytes)
	}
	return headers
}

func (request *CompleteMultipartUploadRequest) request() (CompleteMultipartUploadResult, error) {
	var result CompleteMultipartUploadResult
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
