package cloud_storage

import (
	"errors"
	"io"
	"net/http"
	"os"
)

type (
	UploadRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		resource string
		checkMD5 bool
		params   CreateSchedulingUploadResult
		partSize int64
		IDC      string
		callback Callback
	}
)

func (request *UploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *UploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *UploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *UploadRequest) SetObject(object string) {
	request.object = object
}

func (request *UploadRequest) SetResource(resource string) {
	request.resource = resource
}

func (request *UploadRequest) SetPartSize(partSize int64) {
	request.partSize = partSize
}

func (request *UploadRequest) setParams(params CreateSchedulingUploadResult) {
	request.params = params
}

func (request *UploadRequest) SetIDC(IDC string) {
	request.config.IDC = IDC
}

func (request *UploadRequest) SetCheckMD5(checkMD5 bool) {
	request.checkMD5 = checkMD5
}

func (request *UploadRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *UploadRequest) getRequestBody() io.ReadCloser {
	file, err := os.Open(request.resource)
	readerCloser := io.ReadCloser(file)
	if err != nil {
		return nil
	}
	return readerCloser
}

func (request *UploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if !fileExists(request.resource) {
		return errors.New("resource not exist")
	}

	if request.resource == ""{
		return errors.New("resource can not be empty")
	}

	if !fileExists(request.resource) {
		return errors.New("resource not exist")
	}

	return nil
}

func (request *UploadRequest) processResponse(response *http.Response) (UploadResult, error) {
	var result = UploadResult{}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return result, errors.New(response.Status)
		}
		return result, errors.New(bodyParse.Error.Message)
	}
	result.Body = response.Body
	result.HttpStatus = response.StatusCode
	result.ResponseHeaders = response.Header
	return result, nil
}

func (request *UploadRequest) request() (UploadResult, error) {
	var result UploadResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:          request.params.Location,
		Method:       request.params.Method,
		Host:         request.params.RequestHeaders["Host"],
		Headers:      request.params.RequestHeaders,
		Body:         request.getRequestBody(),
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
