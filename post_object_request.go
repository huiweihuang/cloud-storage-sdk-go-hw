package cloud_storage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
)

type (
	PostObjectRequest struct {
		conn                      *Conn
		config                    *Config
		bucket                    string
		object                    string
		resource                  string
		contentMD5                string
		postobjectSuccessRedirect string
		postobjectSuccessStatus   int
		params                    map[string]interface{}
	}
)

func (request *PostObjectRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *PostObjectRequest) setConfig(config *Config) {
	request.config = config
}

func (request *PostObjectRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *PostObjectRequest) SetObject(object string) {
	request.object = object
}

func (request *PostObjectRequest) SetContentMD5(contentMD5 string) {
	request.contentMD5 = contentMD5
}

func (request *PostObjectRequest) SetParams(params map[string]interface{}) {
	request.params = params
}

func (request *PostObjectRequest) SetPostobjectSuccessRedirect(postobjectSuccessRedirect string) {
	request.postobjectSuccessRedirect = postobjectSuccessRedirect
}

func (request *PostObjectRequest) SetPostobjectSuccessStatus(postobjectSuccessStatus int) {
	request.postobjectSuccessStatus = postobjectSuccessStatus
}

func (request *PostObjectRequest) SetResource(resource string) {
	request.resource = resource
}

func (request *PostObjectRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *PostObjectRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	return headers
}

func (request *PostObjectRequest) getRequestBody() (string, io.ReadCloser) {

	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)
	formFile, err := writer.CreateFormFile("file", request.object)
	if err != nil {
		return "", nil
	}

	file, _ := os.Open(request.resource)
	_, err = io.Copy(formFile, file)
	if err != nil {
		return "", nil
	}
	_ = file.Close()

	params := request.getRequestParams()
	for key, val := range params {
		_ = writer.WriteField(key, val.(string))
	}
	_ = writer.Close()
	return writer.FormDataContentType(), ioutil.NopCloser(body)

}

func (request *PostObjectRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	return nil
}

func (request *PostObjectRequest) processResponse(response *http.Response) error {
	var successCode = request.postobjectSuccessStatus
	defer response.Body.Close()
	if successCode == 0 {
		successCode = 200
	}

	if response.StatusCode != successCode {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return errors.New(response.Status)
		}
		return errors.New(bodyParse.Error.Message)
	}
	return nil
}

func (request *PostObjectRequest) getRequestParams() map[string]interface{} {
	return request.params
}

func (request *PostObjectRequest) request() error {
	err := request.validator()
	if err != nil {
		return err
	}

	contentType, body := request.getRequestBody()
	header := request.getHeaders()
	header["Content-Type"] = contentType
	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "POST",
		Host:    request.config.Host,
		Uri:     request.getRequestUri(),
		Headers: header,
		Body:    body,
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
		return err
	}
	return request.processResponse(response)
}
