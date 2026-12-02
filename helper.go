package cloud_storage

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"reflect"
)

func jsonUnmarshal(body io.Reader, v interface{}) error {
	data, err := ioutil.ReadAll(body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func calcMD5(body io.ReadCloser, isBase64 bool) (b64 string, err error) {
	if body != nil {
		md5String := md5.New()
		_, err = io.Copy(md5String, body)
		sum := md5String.Sum(nil)
		if isBase64 {
			b64 = base64.StdEncoding.EncodeToString(sum[:])
		} else {
			b64 = fmt.Sprintf("%x", sum)
		}
		defer body.Close()
		return
	}
	return "", errors.New("file is invalid")

}

func getPartFile(resource string, offset int64, size int64) io.ReadCloser {
	file, err := os.Open(resource)
	if err != nil {
		return nil
	}
	_, err = file.Seek(offset, 0)
	if err != nil {
		return nil
	}
	buffer := make([]byte, size)
	_, err = file.Read(buffer)

	if err != nil {
		fmt.Printf("read file error %s", err.Error())
		return nil
	}
	_ = file.Close()
	reader := bytes.NewReader(buffer)
	return ioutil.NopCloser(reader)
}

func getFileSize(resource string) int64 {
	file, err := os.Open(resource)
	if err != nil {
		return 0
	}
	defer file.Close()
	return tryGetFileSize(file)

}

func fileExists(resource interface{}) bool {
	t := reflect.TypeOf(resource)
	k := t.Kind()
	switch k {
	case reflect.String:
		_, err := os.Stat(resource.(string))
		if err == nil {
			return true
		}
		if os.IsNotExist(err) {
			return false
		}
		//无权限
		return false
	case reflect.Slice:
		return true

	}
	return false
}