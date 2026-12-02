package cloud_storage

import (
	"errors"
	"io"
	"io/ioutil"
	"math"
	"net/http"
	"strconv"
)

type (
	SchedulingUploadPartRequest struct {
		conn     *Conn
		config   *Config
		resource string
		length   int64
		offset   int64
		fileSize int64
		params   CreateSchedulingPartUploadResult
	}
)

func (request *SchedulingUploadPartRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *SchedulingUploadPartRequest) setConfig(config *Config) {
	request.config = config
}

func (request *SchedulingUploadPartRequest) SetResource(resource string) {
	request.resource = resource
}

func (request *SchedulingUploadPartRequest) SetLength(length int64) {
	request.length = length
}

func (request *SchedulingUploadPartRequest) SetOffset(offset int64) {
	offsetAbs := math.Abs(float64(offset))
	offset = int64(offsetAbs)
	if offset > getFileSize(request.resource) {
		offset = 0
	}
	request.offset = offset
}

func (request *SchedulingUploadPartRequest) getFileSize() int64 {
	if request.fileSize == 0 {
		request.fileSize = getFileSize(request.resource)
	}
	return request.fileSize
}

func (request *SchedulingUploadPartRequest) getLength() string {
	lengthFloat := float64(request.length)
	lengthAbs := int64(math.Abs(lengthFloat))
	fileSize := int64(request.getFileSize())
	if lengthAbs > (fileSize - request.offset) {
		return strconv.FormatInt(fileSize-request.offset, 10)

	}
	return strconv.FormatInt(lengthAbs, 10)
}

func (request *SchedulingUploadPartRequest) getRequestBody() io.ReadCloser {
	length, _ := strconv.ParseInt(request.getLength(), 10, 64)
	return getPartFile(request.resource, request.offset, length)
}

func (request *SchedulingUploadPartRequest) validator() error {

	if request.resource == "" {
		return errors.New("resource can not be empty")

	}

	return nil
}

func (request *SchedulingUploadPartRequest) processResponse(response *http.Response) (SchedulingUploadPartResult, error) {
	var result = SchedulingUploadPartResult{
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return result, errors.New(response.Status)
		}
		return result, errors.New(bodyParse.Error.Message)
	}
	result.Response.Body = response.Body
	result.Response.HttpStatus = response.StatusCode
	result.Response.ResponseHeaders = make(map[string]string)
	for k, v := range response.Header {
		if k == "Etag" {
			k = "ETag"
		}
		result.Response.ResponseHeaders[k] = v[0]
	}
	_, ok := result.Response.ResponseHeaders["ETag"]
	if !ok {
		etag, _ := ioutil.ReadAll(response.Body)
		result.Response.ResponseHeaders["ETag"] = string(etag)

	}
	return result, nil
}

func (request *SchedulingUploadPartRequest) request() (SchedulingUploadPartResult, error) {
	var result SchedulingUploadPartResult
	err := request.validator()
	if err != nil {
		return result, err
	}

	//request.params.RequestHeaders["Content-Length"] = request.getLength()
	length, _ := strconv.ParseInt(request.getLength(), 10, 64)
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:          request.params.Location,
		Method:       request.params.Method,
		Host:         request.params.RequestHeaders["Host"],
		Headers:      request.params.RequestHeaders,
		Body:         request.getRequestBody(),
		BodySize:     length,
		IsNotAuthCal: true,
		//Params:  request.getRequestParams(),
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
