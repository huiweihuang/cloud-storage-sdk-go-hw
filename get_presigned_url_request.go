package cloud_storage

import (
	"crypto/hmac"
	"crypto/sha1"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type (
	GetPreSignedUrlRequest struct {
		conn    *Conn
		config  *Config
		bucket  string
		object  string
		headers map[string]string
		expires string
	}
)

func (request *GetPreSignedUrlRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *GetPreSignedUrlRequest) setConfig(config *Config) {
	request.config = config
}

func (request *GetPreSignedUrlRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *GetPreSignedUrlRequest) SetObject(object string) {
	request.object = object
}

func (request *GetPreSignedUrlRequest) SetHeaders(headers map[string]string) {
	request.headers = headers
}

func (request *GetPreSignedUrlRequest) SetExpires(expires string) {
	request.expires = expires
}

func (request *GetPreSignedUrlRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s/%s", request.bucket, request.object)
}

func (request *GetPreSignedUrlRequest) getHeaders() map[string]string {
	headers := make(map[string]string)
	for k, v := range request.headers {
		headers[k] = v
	}
	return headers
}

func (request *GetPreSignedUrlRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}
	if request.object == "" {
		return errors.New("object can not be empty")
	}
	return nil
}

func (request *GetPreSignedUrlRequest) processResponse(response *http.Response) (io.Reader, error) {
	defer response.Body.Close()
	if response.StatusCode != 200 {
		var bodyParse = &ErrorResponse{}
		_ = jsonUnmarshal(response.Body, bodyParse)
		if bodyParse.Error.Code == "" {
			return nil, errors.New(response.Status)
		}
		return nil, errors.New(bodyParse.Error.Message)
	}
	return response.Body, nil
}

func (request *GetPreSignedUrlRequest) request() map[string]string {
	err := request.validator()
	if err != nil {
		return nil
	}
	now := time.Now()

	Headers := request.getHeaders()
	var canonicalHeaders, signedHeaders []string
	Headers["Host"] = request.config.Host

	var keys2 []string
	for k := range Headers {
		keys2 = append(keys2, k)
	}
	sort.Strings(keys2)
	//拼接
	for _, k := range keys2 {
		if request.conn.isParamSign(k) {
			canonicalHeaders = append(canonicalHeaders, strings.ToLower(k)+":"+(Headers[k]))
			signedHeaders = append(signedHeaders, strings.ToLower(k))
		}
	}

	canonicalParams := make(map[string]string)
	canonicalParams["x-tss-accesskeyid"] = request.config.AccessKeyID
	canonicalParams["x-tss-algorithm"] = request.config.SignatureHeader
	canonicalParams["x-tss-signedheaders"] = strings.Join(signedHeaders, ";")
	canonicalParams["x-tss-date"] = now.UTC().Format("20060102T150405Z")
	canonicalParams["x-tss-expires"] = request.expires

	var keys []string
	for k := range canonicalParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	u := url.Values{}
	//拼接
	for _, k := range keys {
		u.Set(k, canonicalParams[k])
	}


	var canonicalRequest = []string{
		"GET",
		request.getRequestUri(),
		u.Encode(),
		strings.Join(canonicalHeaders, "\n"),
	}
	canonicalRequestString := strings.Join(canonicalRequest, "\n")

	//"TSS1-HMAC-SHA1" + "\n" +
	//Date + "\n" +
	//CanonicalRequest

	var stringToSign = []string{
		request.config.SignatureHeader,
		now.UTC().Format("20060102T150405Z"),
		canonicalRequestString,
	}

	stringToSignString := strings.Join(stringToSign, "\n") + "\n"
	//HMAC-SHA1(AccessKeySecret, StringToSign)
	h := hmac.New(func() hash.Hash { return sha1.New() }, []byte(request.conn.config.AccessKeySecret))
	io.WriteString(h, stringToSignString)
	//signedStr := base64.StdEncoding.EncodeToString(h.Sum(nil))
	signedStr := fmt.Sprintf("%x", h.Sum(nil))
	canonicalParams["x-tss-signature"] = signedStr
	return canonicalParams;
}
