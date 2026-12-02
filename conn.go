package cloud_storage

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"fmt"
	"hash"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Conn defines OSS Conn
type Conn struct {
	config *Config
	client *http.Client
}

// init initializes Conn
func (conn *Conn) init(config *Config, client *http.Client) error {
	if client == nil {
		// New transport
		transport := newTransport(conn)
		client = &http.Client{Transport: transport}
	}

	conn.config = config
	conn.client = client

	return nil
}

// Do sends request and returns the response
func (conn Conn) Do(request *HttpRequest) (*http.Response, error) {
	urlParams := conn.getURLParams(request.Params)
	method := strings.ToUpper(request.Method)
	var urlParse *url.URL
	var err error
	if !request.IsNotAuthCal {
		request.Uri = url.QueryEscape(request.Uri)
		request.Uri = strings.Replace(request.Uri, 	"+", "%20", -1)
		request.Uri = strings.Replace(request.Uri, "%2F", "/", -1 )
		newUrl := conn.config.Scheme + conn.config.ProxyHost + request.Uri
		if urlParams != "" {
			newUrl += "?" + urlParams
		}
		urlParse, err = url.ParseRequestURI(newUrl)
		if err != nil {
			return nil, err
		}
		request.Uri = strings.Replace(request.Uri, "%25", "%", -1 )
	} else {

		re3, _ := regexp.Compile(`(%+)%+`);
		re3.Longest()
		//replace := strings.NewReplacer("%", "${1}%")
		rep := re3.ReplaceAllStringFunc(request.URL, func(b string) string {
			tail := b[:1]
			head := strings.Replace(string(b[0:len(b)-1]), "%", "%25", -1);
			return head+tail
		});
		urlParse, err = url.ParseRequestURI(rep)
		if err != nil {
			return nil, err
		}
	}
	req := &http.Request{
		Method:     method,
		URL:        urlParse,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Host:       request.Host,
		Body:       request.Body,
	}
	if request.BodySize != 0 {
		req.ContentLength = request.BodySize
	}
	if request.Headers != nil {
		for k, v := range request.Headers {
			req.Header.Set(k, v)
		}
	}
	req.Header.Set("User-Agent", "tss-go-sdk-v3.2.0")
	if request.IsNotAuthCal != true {
		conn.sign(req, request)

	}

	if conn.config.LogLevel >= Debug {
		conn.LoggerHTTPReq(req)
	}

	resp, err := conn.client.Do(req)
	if err != nil {
		conn.config.WriteLog(Debug, "[Resp:%p]http error:%s\n", req, err.Error())
		return nil, err
	}
	if conn.config.LogLevel >= Debug {
		//print out http resp
		conn.LoggerHTTPResp(req, resp)
	}

	return resp, nil
}

func (conn Conn) sign(req *http.Request, request *HttpRequest) {
	//CanonicalRequest = HTTPMethod + "\n"
	//                   + CanonicalURI + "\n"
	//                   + CanonicalQueryString + "\n"
	//                   + CanonicalHeaders

	canonicalParams := request.Params
	var keys []string
	for k := range canonicalParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	u := url.Values{}
	//拼接
	for _, k := range keys {
		u.Set(k, canonicalParams[k].(string))
	}

	var canonicalHeaders, signedHeaders []string
	now := time.Now()
	date := now.UTC().Format(http.TimeFormat)
	if request.Headers == nil {
		request.Headers = make(map[string]string)

	}
	request.Headers["x-tss-date"] = date
	request.Headers["Host"] = req.Host
	req.Header.Set("x-tss-date", date)
	req.Header.Set("Host", req.Host)

	var keys2 []string
	for k := range request.Headers {
		keys2 = append(keys2, k)
	}
	sort.Strings(keys2)
	//拼接
	for _, k := range keys2 {
		if conn.isParamSign(k) {
			canonicalHeaders = append(canonicalHeaders, strings.ToLower(k)+":"+(request.Headers[k]))
			signedHeaders = append(signedHeaders, strings.ToLower(k))
		}
	}

	var canonicalRequest = []string{
		request.Method,
		request.Uri,
		u.Encode(),
		strings.Join(canonicalHeaders, "\n"),
	}
	canonicalRequestString := strings.Join(canonicalRequest, "\n")

	//"TSS1-HMAC-SHA1" + "\n" +
	//Date + "\n" +
	//CanonicalRequest

	var stringToSign = []string{
		conn.config.SignatureHeader,
		now.UTC().Format("20060102T150405Z"),
		canonicalRequestString,
	}

	stringToSignString := strings.Join(stringToSign, "\n") + "\n"
	//HMAC-SHA1(AccessKeySecret, StringToSign)
	h := hmac.New(func() hash.Hash { return sha1.New() }, []byte(conn.config.AccessKeySecret))
	io.WriteString(h, stringToSignString)
	//signedStr := base64.StdEncoding.EncodeToString(h.Sum(nil))
	signedStr := fmt.Sprintf("%x", h.Sum(nil))
	authorization := conn.config.SignatureHeader + " AccessKeyId=" + conn.config.AccessKeyID + ",SignedHeaders=" + strings.Join(signedHeaders, ";") + ",Signature=" + signedStr
	req.Header.Set("Authorization", authorization)
}

func (conn Conn) getURLParams(params map[string]interface{}) string {
	// Sort
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	//sort.Strings(keys)

	// Serialize
	var buf bytes.Buffer
	for _, k := range keys {
		if buf.Len() > 0 {
			buf.WriteByte('&')
		}
		buf.WriteString(url.QueryEscape(k))
		if params[k] != nil {
			buf.WriteString("=" + strings.Replace(url.QueryEscape(params[k].(string)), "+", "%20", -1))
		}
	}

	return buf.String()
}

func (conn Conn) isParamSign(paramKey string) bool {
	key := strings.ToLower(paramKey)
	if key == "content-md5" || key == "host" || strings.HasPrefix(key, "x-tss") {
		return true
	}
	return false
}

func tryGetFileSize(f *os.File) int64 {
	fInfo, _ := f.Stat()
	return fInfo.Size()
}

// LoggerHTTPReq Print the header information of the http request
func (conn Conn) LoggerHTTPReq(req *http.Request) {
	var logBuffer bytes.Buffer
	logBuffer.WriteString(fmt.Sprintf("[Req:%p]Method:%s\t", req, req.Method))
	logBuffer.WriteString(fmt.Sprintf("Host:%s\t", req.URL.Host))
	logBuffer.WriteString(fmt.Sprintf("Path:%s\t", req.URL.Path))
	logBuffer.WriteString(fmt.Sprintf("Query:%s\t", req.URL.RawQuery))
	logBuffer.WriteString(fmt.Sprintf("Header info:"))

	for k, v := range req.Header {
		var valueBuffer bytes.Buffer
		for j := 0; j < len(v); j++ {
			if j > 0 {
				valueBuffer.WriteString(" ")
			}
			valueBuffer.WriteString(v[j])
		}
		logBuffer.WriteString(fmt.Sprintf("\t%s:%s", k, valueBuffer.String()))
	}
	conn.config.WriteLog(Debug, "%s\n", logBuffer.String())
}

// LoggerHTTPResp Print Response to http request
func (conn Conn) LoggerHTTPResp(req *http.Request, resp *http.Response) {
	var logBuffer bytes.Buffer
	logBuffer.WriteString(fmt.Sprintf("[Resp:%p]StatusCode:%d\t", req, resp.StatusCode))
	logBuffer.WriteString(fmt.Sprintf("Header info:"))
	for k, v := range resp.Header {
		var valueBuffer bytes.Buffer
		for j := 0; j < len(v); j++ {
			if j > 0 {
				valueBuffer.WriteString(" ")
			}
			valueBuffer.WriteString(v[j])
		}
		logBuffer.WriteString(fmt.Sprintf("\t%s:%s", k, valueBuffer.String()))
	}
	conn.config.WriteLog(Debug, "%s\n", logBuffer.String())
}

// timeoutConn handles HTTP timeout
type timeoutConn struct {
	conn        net.Conn
	timeout     time.Duration
	longTimeout time.Duration
}

func newTimeoutConn(conn net.Conn, timeout time.Duration, longTimeout time.Duration) *timeoutConn {
	_ = conn.SetReadDeadline(time.Now().Add(longTimeout))
	return &timeoutConn{
		conn:        conn,
		timeout:     timeout,
		longTimeout: longTimeout,
	}
}

func (c *timeoutConn) Read(b []byte) (n int, err error) {
	_ = c.SetReadDeadline(time.Now().Add(c.timeout))
	n, err = c.conn.Read(b)
	_ = c.SetReadDeadline(time.Now().Add(c.longTimeout))
	return n, err
}

func (c *timeoutConn) Write(b []byte) (n int, err error) {
	_ = c.SetWriteDeadline(time.Now().Add(c.timeout))
	n, err = c.conn.Write(b)
	_ = c.SetReadDeadline(time.Now().Add(c.longTimeout))
	return n, err
}

func (c *timeoutConn) Close() error {
	return c.conn.Close()
}

func (c *timeoutConn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

func (c *timeoutConn) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}

func (c *timeoutConn) SetDeadline(t time.Time) error {
	return c.conn.SetDeadline(t)
}

func (c *timeoutConn) SetReadDeadline(t time.Time) error {
	return c.conn.SetReadDeadline(t)
}

func (c *timeoutConn) SetWriteDeadline(t time.Time) error {
	return c.conn.SetWriteDeadline(t)
}
