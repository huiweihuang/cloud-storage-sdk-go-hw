package cloud_storage

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"reflect"
)

type (
	PutObjectRequest struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		resource interface{}
		body     io.ReadCloser
		checkMD5 bool
		callback Callback
	}
)

func (request *PutObjectRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *PutObjectRequest) setConfig(config *Config) {
	request.config = config
}

func (request *PutObjectRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *PutObjectRequest) SetObject(object string) {
	request.object = object
}

func (request *PutObjectRequest) SetResource(resource interface{}) {
	request.resource = resource
}

func (request *PutObjectRequest) SetCheckMD5(checkMD5 bool) {
	request.checkMD5 = checkMD5
}

func (request *PutObjectRequest) SetCallback(callback Callback) {
	request.callback = callback
}

func (request *PutObjectRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *PutObjectRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	if request.checkMD5 {
		md5, err := calcMD5(request.getRequestBody(), true)
		if err == nil {
			headers["Content-MD5"] = md5
		}
	}

	if request.callback.CallbackUrl != "" {
		callbackBytes, _ := json.Marshal(request.callback)
		headers["x-tss-callback"] = base64.StdEncoding.EncodeToString(callbackBytes)
	}
	return headers
}

func (request *PutObjectRequest) getRequestBody() io.ReadCloser {

	t := reflect.TypeOf(request.resource)
	k := t.Kind()
	switch k {
	case reflect.String:
		file, err := os.Open(request.resource.(string))
		readerCloser := io.ReadCloser(file)
		if err != nil {
			return nil
		}
		return readerCloser
	case reflect.Slice:
		var content = request.resource.([]byte)
		reader := bytes.NewReader(content)
		return ioutil.NopCloser(reader)

	}
	return nil

}

func (request *PutObjectRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")
	}

	if request.resource == nil{
		return errors.New("resource can not be empty")
	}

	if !fileExists(request.resource) {
		return errors.New("resource not exist")
	}

	return nil
}

func (request *PutObjectRequest) processResponse(response *http.Response) error {
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return errors.New(response.Status)
		}
		return errors.New(bodyParse.Error.Message)
	}
	return nil
}

func (request *PutObjectRequest) request() error {
	err := request.validator()
	if err != nil {
		return err
	}

	retryTimes := request.conn.config.RateLimit.getHttpRetryTimes()
HttpRetry:
	var requestParams = &HttpRequest{
		URL:     request.config.Scheme + request.config.ProxyHost + request.getRequestUri(),
		Method:  "PUT",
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
		return err
	}

	return request.processResponse(response)
}
