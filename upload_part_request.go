package cloud_storage

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"net/http"
	"os"
	"strconv"
)

type (
	UploadPartRequest struct {
		conn         *Conn
		config       *Config
		bucket       string
		object       string
		uploadId     string
		resource     string
		checkMD5     bool
		partNumber   int64
		length       int64
		offset       int64
		fileSize     int64
		partResource os.File
	}
)

func (request *UploadPartRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *UploadPartRequest) setConfig(config *Config) {
	request.config = config
}

func (request *UploadPartRequest) SetUploadId(uploadId string) {
	request.uploadId = uploadId
}

func (request *UploadPartRequest) SetResource(resource string) {
	request.resource = resource
}

func (request *UploadPartRequest) SetCheckMD5(checkMD5 bool) {
	request.checkMD5 = checkMD5
}

func (request *UploadPartRequest) SetPartNumber(partNumber int64) {
	request.partNumber = partNumber
}

func (request *UploadPartRequest) SetLength(length int64) {
	request.length = length
}

func (request *UploadPartRequest) getFileSize() int64 {
	if request.fileSize == 0 {
		request.fileSize = getFileSize(request.resource)
	}
	return request.fileSize
}

func (request *UploadPartRequest) getLength() string {
	lengthFloat := float64(request.length)
	lengthAbs := int64(math.Abs(lengthFloat))
	fileSize := int64(request.getFileSize())
	if lengthAbs > (fileSize - request.offset) {
		return strconv.FormatInt(fileSize-request.offset, 10)

	}
	return strconv.FormatInt(lengthAbs, 10)
}

func (request *UploadPartRequest) SetOffset(offset int64) {
	offsetAbs := math.Abs(float64(offset))
	offset = int64(offsetAbs)
	if offset > request.getFileSize() {
		offset = 0
	}
	request.offset = offset
}

func (request *UploadPartRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *UploadPartRequest) SetObject(object string) {
	request.object = object
}

func (request *UploadPartRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *UploadPartRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if request.uploadId == "" {
		return errors.New("uploadId can not be empty")
	}

	if request.resource == "" {
		return errors.New("resource can not be empty")
	}

	if !fileExists(request.resource) {
		return errors.New("resource not exist")
	}

	if request.partNumber == 0 {
		return errors.New("partNumber can not be empty")
	}
	return nil
}

func (request *UploadPartRequest) getRequestParams() map[string]interface{} {
	params := make(map[string]interface{})
	params["uploads"] = ""
	params["upload_id"] = request.uploadId
	params["part_number"] = strconv.FormatInt(request.partNumber, 10)

	return params
}

func (request *UploadPartRequest) getRequestBody() io.ReadCloser {
	length, _ := strconv.ParseInt(request.getLength(), 10, 64)
	return getPartFile(request.resource, request.offset, length)
}

func (request *UploadPartRequest) processResponse(response *http.Response) (UploadPartResult, error) {
	var result UploadPartResult
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return result, errors.New(response.Status)
		}
		return result, errors.New(bodyParse.Error.Message)
	}
	etag := response.Header.Get("ETag")
	if etag == "" {
		bytesString, _ := ioutil.ReadAll(response.Body)
		etag = string(bytesString)
	}

	result = UploadPartResult{
		Etag: etag,
	}

	return result, nil
}

func (request *UploadPartRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	headers["Content-Length"] = request.getLength()
	if request.checkMD5 {
		readCloser := request.getRequestBody()
		md5, err := calcMD5(readCloser, true)
		if err == nil {
			headers["Content-MD5"] = md5
		}
	}

	return headers
}

func (request *UploadPartRequest) request() (UploadPartResult, error) {
	var result UploadPartResult
	err := request.validator()
	if err != nil {
		return result, err
	}
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "PUT",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Params:  request.getRequestParams(),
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
	ret, err := request.processResponse(response)
	if err == nil {
		ret.PartNumber = request.partNumber
	}
	return ret, err
}
