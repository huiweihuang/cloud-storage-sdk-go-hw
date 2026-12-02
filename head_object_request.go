package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"net/http"
)

type (
	HeadObjectRequest struct {
		conn              *Conn
		config            *Config
		bucket            string
		object            string
		ifModifiedSince   string
		ifUnModifiedSince string
		ifMatch           string
		ifNoneMatch       string
	}
)

func (request *HeadObjectRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *HeadObjectRequest) setConfig(config *Config) {
	request.config = config
}

func (request *HeadObjectRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *HeadObjectRequest) SetIfNoneMatch(ifNoneMatch string) {
	request.ifNoneMatch = ifNoneMatch
}

func (request *HeadObjectRequest) SetIfModifiedSince(ifModifiedSince string) {
	request.ifModifiedSince = ifModifiedSince
}

func (request *HeadObjectRequest) SetIfUnModifiedSince(ifUnModifiedSince string) {
	request.ifUnModifiedSince = ifUnModifiedSince
}
func (request *HeadObjectRequest) SetIfMatch(ifMatch string) {
	request.ifMatch = ifMatch
}

func (request *HeadObjectRequest) SetObject(object string) {
	request.object = object
}
func (request *HeadObjectRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *HeadObjectRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	if request.ifModifiedSince != "" {
		headers["If-Modified-Since"] = request.ifModifiedSince
	}
	if request.ifModifiedSince != "" {
		headers["If-Unmodified-Since"] = request.ifUnModifiedSince
	}
	if request.ifModifiedSince != "" {
		headers["If-Match"] = request.ifMatch
	}
	if request.ifModifiedSince != "" {
		headers["If-None-Match"] = request.ifNoneMatch
	}
	return headers
}

func (request *HeadObjectRequest) getRequestBody() io.ReadCloser {
	return nil
}

func (request *HeadObjectRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}
	return nil
}

func (request *HeadObjectRequest) processResponse(response *http.Response) (HeadObjectResult, error) {
	var result HeadObjectResult
	statusCode := response.StatusCode
	defer response.Body.Close()
	if statusCode != 200 && statusCode != 304 && statusCode != 412 && statusCode != 404 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return result, errors.New(response.Status)
		}
		return result, errors.New(bodyParse.Error.Message)
	}
	exist := 0
	if statusCode != 404 {
		exist = 1
	}
	result = HeadObjectResult{
		Header:       response.Header,
		ResponseCode: statusCode,
		Exist:        exist,
	}
	return result, nil
}

func (request *HeadObjectRequest) request() (HeadObjectResult, error) {
	var result HeadObjectResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "HEAD",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Headers: request.getHeaders(),
		Body:    request.getRequestBody(),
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
