package cloud_storage

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"time"
)

type (
	SignFormRequest struct {
		conn           *Conn
		config         *Config
		bucket         string
		userFormInputs map[string]interface{}
		conditions     []interface{}
		expires        int64
	}
)

func (request *SignFormRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *SignFormRequest) setConfig(config *Config) {
	request.config = config
}

func (request *SignFormRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *SignFormRequest) SetExpires(expires int64) {
	request.expires = expires
}

func (request *SignFormRequest) SetConditions(conditions []interface{}) {
	request.conditions = conditions
}

func (request *SignFormRequest) SetUserFormInputs(userFormInputs map[string]interface{}) {
	request.userFormInputs = userFormInputs
}

func (request *SignFormRequest) getRequestUri() string {
	return fmt.Sprintf("/v3/%s", request.bucket)
}

func (request *SignFormRequest) getSignature(policy string) string {
	h := hmac.New(func() hash.Hash { return sha1.New() }, []byte(request.config.AccessKeySecret))
	io.WriteString(h, policy)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (request *SignFormRequest) getPolicy(now time.Time) string {
	var policy = make(map[string]interface{})
	policy["expiration"] = now.Add(time.Duration(request.expires)).UTC().Format("20060102T150405Z")
	policy["conditions"] = request.conditions
	policyJson, _ := json.Marshal(policy)
	return base64.StdEncoding.EncodeToString(policyJson)
}

func (request *SignFormRequest) request() SignFormResult {
	now := time.Now()
	var result = SignFormResult{}
	var formAttributes = make(map[string]string)
	formAttributes["action"] = request.config.Host + request.getRequestUri()
	formAttributes["method"] = "POST"
	formAttributes["enctype"] = "multipart/form-data"
	result.FormAttributes = formAttributes

	var formInputs = make(map[string]interface{})
	for k, v := range request.userFormInputs {
		formInputs[k] = v
	}
	formInputs["x-tss-algorithm"] = request.config.SignatureHeader
	formInputs["x-tss-accesskeyid"] = request.config.AccessKeyID
	formInputs["x-tss-date"] = now.UTC().Format("20060102T150405Z")
	var policy string
	policy = request.getPolicy(now)
	formInputs["policy"] = policy
	formInputs["xtss-signature"] = request.getSignature(policy)

	result.FormInputs = formInputs
	return result
}
