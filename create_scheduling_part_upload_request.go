package cloud_storage

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

type (
	CreateSchedulingPartUploadRequest struct {
		conn       *Conn
		config     *Config
		bucket     string
		object     string
		uploadId   string
		contentMD5 string
		partNumber int64
	}
)

func (request *CreateSchedulingPartUploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *CreateSchedulingPartUploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *CreateSchedulingPartUploadRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *CreateSchedulingPartUploadRequest) SetContentMD5(contentMD5 string) {
	request.contentMD5 = contentMD5
}

func (request *CreateSchedulingPartUploadRequest) SetPartNumber(partNumber int64) {
	request.partNumber = partNumber
}

func (request *CreateSchedulingPartUploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *CreateSchedulingPartUploadRequest) SetObject(object string) {
	request.object = object
}

func (request *CreateSchedulingPartUploadRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *CreateSchedulingPartUploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if request.uploadId == "" {
		return errors.New("uploadId can not be empty")
	}

	if request.partNumber == 0 {
		return errors.New("partNumber can not be empty")
	}
	return nil
}

func (request *CreateSchedulingPartUploadRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["scheduling_uploads"] = ""
	params["upload_id"] = request.uploadId
	params["part_number"] = strconv.FormatInt(request.partNumber, 10)

	return params
}

func (request *CreateSchedulingPartUploadRequest) processResponse(response *http.Response) (CreateSchedulingPartUploadResult, error) {
	var result CreateSchedulingPartUploadResult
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

func (request *CreateSchedulingPartUploadRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	//headers["Content-MD5"] = request.contentMD5
	return headers
}

func (request *CreateSchedulingPartUploadRequest) request() (CreateSchedulingPartUploadResult, error) {
	var result CreateSchedulingPartUploadResult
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
