package cloud_storage

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
)

type (
	GetUploadTokenRequest struct {
		conn            *Conn
		config          *Config
		policy          map[string]interface{}
		durationSeconds time.Duration
		callback        Callback
	}
)

func (request *GetUploadTokenRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *GetUploadTokenRequest) setConfig(config *Config) {
	request.config = config
}

func (request *GetUploadTokenRequest) SetPolicy(policy map[string]interface{}) {
	request.policy = policy
}

func (request *GetUploadTokenRequest) SetDurationSeconds(durationSeconds time.Duration) {
	request.durationSeconds = durationSeconds
}

func (request *GetUploadTokenRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *GetUploadTokenRequest) getRequestUri() string {
	return "/sts/upload_token"
}

func (request *GetUploadTokenRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	if request.callback.CallbackUrl != "" {
		callbackBytes, _ := json.Marshal(request.callback)
		headers["x-tss-callback"] = base64.StdEncoding.EncodeToString(callbackBytes)
	}
	return headers
}

func (request *GetUploadTokenRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *GetUploadTokenRequest) validator() error {
	if request.policy == nil {
		return errors.New("policy can not be empty")
	}

	return nil
}

func (request *GetUploadTokenRequest) processResponse(response *http.Response) (GetUploadTokenResult, error) {
	var result GetUploadTokenResult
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

func (request *GetUploadTokenRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	if request.durationSeconds == 0 {
		request.durationSeconds = 3600 * time.Second
	}
	params["duration_seconds"] = strconv.FormatFloat(request.durationSeconds.Seconds(), 'f', -1, 64)
	var policy string
	policyJson, _ := json.Marshal(request.policy)
	policy = base64.StdEncoding.EncodeToString(policyJson)
	params["policy"] = policy
	return params
}

func (request *GetUploadTokenRequest) request() (GetUploadTokenResult, error) {
	var result GetUploadTokenResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "GET",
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
	result, err = request.processResponse(response)
	return result, err
}
