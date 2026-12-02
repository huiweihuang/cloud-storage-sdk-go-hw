package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type (
	ListPartsRequest struct {
		conn             *Conn
		config           *Config
		bucket           string
		object           string
		uploadId         string
		maxParts         int64
		partNumberMarker int64
	}
)

func (request *ListPartsRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *ListPartsRequest) setConfig(config *Config) {
	request.config = config
}

func (request *ListPartsRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *ListPartsRequest) SetObject(object string) {
	request.object = object
}

func (request *ListPartsRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *ListPartsRequest) SetMaxParts(maxParts int64) {
	request.maxParts = maxParts
}

func (request *ListPartsRequest) SetPartNumberMarker(partNumberMarker int64) {
	request.partNumberMarker = partNumberMarker
}

func (request *ListPartsRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *ListPartsRequest) validator() error {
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

func (request *ListPartsRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["upload_id"] = request.uploadId
	params["part_number_marker"] = strconv.FormatInt(request.partNumberMarker, 10)
	if request.maxParts == 0 {
		request.maxParts = 1000
	}
	params["max_parts"] = strconv.FormatInt(request.maxParts, 10)
	return params
}

func (request *ListPartsRequest) processResponse(response *http.Response) (ListPartsResult, error) {
	var result ListPartsResult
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

func (request *ListPartsRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *ListPartsRequest) request() (ListPartsResult, error) {
	var result ListPartsResult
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
