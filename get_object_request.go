package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

type (
	GetObjectRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		getRange int
	}
)

func (request *GetObjectRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *GetObjectRequest) setConfig(config *Config) {
	request.config = config
}

func (request *GetObjectRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *GetObjectRequest) SetObject(object string) {
	request.object = object
}

func (request *GetObjectRequest) SetRange(getRange int) {
	request.getRange = getRange
}

func (request *GetObjectRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *GetObjectRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	var getRange = strconv.Itoa(request.getRange)
	if getRange != "0" {
		headers["Range"] = strconv.Itoa(request.getRange)
	}
	return headers
}

func (request *GetObjectRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *GetObjectRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	return nil
}

func (request *GetObjectRequest) processResponse(response *http.Response) (io.Reader, error) {
	if response.StatusCode != 200 {
		defer response.Body.Close()
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return nil, errors.New(response.Status)
		}
		return nil, errors.New(bodyParse.Error.Message)
	}
	return response.Body, nil
}

func (request *GetObjectRequest) request() (io.Reader, error) {
	err := request.validator()
	if err != nil {
		return nil, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "GET",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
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
		return nil, err
	}
	return request.processResponse(response)
}
