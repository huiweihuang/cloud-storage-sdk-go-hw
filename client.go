package cloud_storage

import (
	"io"
	"net/http"
	"os"
	"time"
)

type (
	Client struct {
		Config     *Config
		Conn       *Conn
		HTTPClient *http.Client
		//retryTimes int
	}
)

func NewStorageClient(accessKeyID, accessKeySecret string, options ...ConfigOption) (*Client, error) {
	// Configuration
	config := getDefaultConfig()
	config.AccessKeyID = accessKeyID
	config.AccessKeySecret = accessKeySecret
	conn := &Conn{
		config: config,
	}
	client := &Client{
		Config:     config,
		Conn:       conn,
		//retryTimes: 0,
	}

	for _, option := range options {
		option(config)
	}

	err := conn.init(config, client.HTTPClient)
	return client, err
}

func (client Client) CreateBucket(request CreateBucketRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	err := request.request()
	return err
}

func (client Client) GetBucketInfo(request GetBucketInfoRequest) (GetBucketInfoResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	result, err := request.request()
	return result, err
}

func (client Client) DeleteBucket(request DeleteBucketRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) ListObjects(request ListObjectsRequest) (ListObjectsResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	result, err := request.request()
	return result, err
}

func (client Client) PutObject(request PutObjectRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) GetObject(request GetObjectRequest) (io.Reader, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) DeleteObject(request DeleteObjectRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) GetPreSignedUrl(request GetPreSignedUrlRequest) map[string]string {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CreateSchedulingUpload(request CreateSchedulingUploadRequest) (CreateSchedulingUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CreateSchedulingPartUpload(request CreateSchedulingPartUploadRequest) (CreateSchedulingPartUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CompleteSchedulingUpload(request CompleteSchedulingUploadRequest) (CompleteSchedulingUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) Upload(uploadRequest UploadRequest) (CompleteSchedulingUploadResult, error) {
	var result CompleteSchedulingUploadResult
	fileSize := getFileSize(uploadRequest.resource)
	if uploadRequest.partSize == 0 {
		uploadRequest.partSize = int64(5 * 1024 * 1024)
	}
	partSize := uploadRequest.partSize

	if fileSize <= partSize {

		request := CreateSchedulingUploadRequest{
			conn:   client.Conn,
			config: client.Config,
		}
		request.SetBucket(uploadRequest.bucket)
		request.SetObject(uploadRequest.object)
		request.SetIDC(client.Config.IDC)
		file, err := os.Open(uploadRequest.resource)
		md5, err := calcMD5(file, true)
		if err != nil {
			return result, err
		}
		request.SetContentMD5(md5)

		createResult, err := request.request()
		if err != nil {
			return result, err
		}
		uploadRequest.setConfig(client.Config)
		uploadRequest.setConn(client.Conn)
		uploadRequest.setParams(createResult)
		uploadResponse, err := uploadRequest.request()

		completeRequest := CompleteSchedulingUploadRequest{
			conn:   client.Conn,
			config: client.Config,
		}

		completeRequest.SetBucket(uploadRequest.bucket)
		completeRequest.SetObject(uploadRequest.object)
		completeRequest.SetUploadId(createResult.UploadId)
		completeRequest.SetCallback(uploadRequest.callback)
		//retryTimes = retryTimes + 1
		//client.retryTimes = client.retryTimes + 1
		//if err != nil && retryTimes <= 3 && client.retryTimes < client.Config.MaxRetryTimesGlobal {
		//	goto retrySmall
		//}
		var body = make(map[string]interface{})
		if err != nil {
			body["error"] = err.Error()
			body["http_status"] = "500"
			completeRequest.SetBody(body)
			completeResponse, _ := completeRequest.request()
			return completeResponse, err
		} else {
			body["response_headers"] = uploadResponse.ResponseHeaders
			body["http_status"] = uploadResponse.HttpStatus
			body["body"] = uploadResponse.Body
			completeRequest.SetBody(body)
		}
		return completeRequest.request()
	} else {
		createSchedulingRequest := CreateSchedulingMultipartUploadRequest{
			conn:   client.Conn,
			config: client.Config,
			bucket: uploadRequest.bucket,
			object: uploadRequest.object,
			IDC:    client.Config.IDC,
		}
		createSchedulingResult, err := createSchedulingRequest.request()
		if err != nil {
			return result, err
		}

		i := int64(1)
		var partsResult []SchedulingUploadPartResult

		for offset := int64(0); offset < fileSize; offset = offset + partSize {
			data := getPartFile(uploadRequest.resource, offset, partSize)
			contentMD5, err := calcMD5(data, true)
			if err != nil {
				return result, err

			}
			createSchedulingPartUploadRequest := CreateSchedulingPartUploadRequest{
				conn:       client.Conn,
				config:     client.Config,
				bucket:     uploadRequest.bucket,
				object:     uploadRequest.object,
				uploadId:   createSchedulingResult.UploadId,
				contentMD5: contentMD5,
				partNumber: i,
			}
			createSchedulingPartUploadResult, err := createSchedulingPartUploadRequest.request()
			if err != nil {
				return result, err
			}

		//	retryTimes := 0
		//retryLarge:
			uploadPartRequest := SchedulingUploadPartRequest{
				conn:     client.Conn,
				config:   client.Config,
				resource: uploadRequest.resource,
				length:   partSize,
				offset:   offset,
				params:   createSchedulingPartUploadResult,
				fileSize: fileSize,
			}
			partResult, err := uploadPartRequest.request()

			//retryTimes = retryTimes + 1
			//client.retryTimes = client.retryTimes + 1
			//if err != nil && retryTimes <= 3 && client.retryTimes < client.Config.MaxRetryTimesGlobal {
			//	goto retryLarge

			//}
			if err != nil {
				abortRequest := AbortSchedulingMultipartUploadRequest{
					conn:     client.Conn,
					config:   client.Config,
					bucket:   uploadRequest.bucket,
					object:   uploadRequest.object,
					uploadId: createSchedulingResult.UploadId,
				}
				_ = abortRequest.request()
				return result, err
			}
			partResult.PartNumber = i
			partsResult = append(partsResult, partResult)
			i++
		}
		completeRequest := CompleteSchedulingMultipartUploadRequest{
			conn:     client.Conn,
			config:   client.Config,
			bucket:   uploadRequest.bucket,
			object:   uploadRequest.object,
			uploadId: createSchedulingResult.UploadId,
			body:     partsResult,
			callback: uploadRequest.callback,
		}

		completeResult, err := completeRequest.request()
		if err == nil {
			result = CompleteSchedulingUploadResult(completeResult)
		}
		return result, err
	}

}

func (client Client) CreateMultipartUpload(request CreateMultipartUploadRequest) (CreateMultipartUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CreateSchedulingMultipartUpload(request CreateSchedulingMultipartUploadRequest) (CreateSchedulingMultipartUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) UploadPart(request UploadPartRequest) (UploadPartResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) AbortMultipartUpload(request AbortMultipartUploadRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) AbortSchedulingMultipartUpload(request AbortSchedulingMultipartUploadRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CompleteMultipartUpload(request CompleteMultipartUploadRequest) (CompleteMultipartUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) CompleteSchedulingMultipartUpload(request CompleteSchedulingMultipartUploadRequest) (CompleteSchedulingMultipartUploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) ListParts(request ListPartsRequest) (ListPartsResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) ListSchedulingParts(request ListSchedulingPartsRequest) (ListSchedulingPartsResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

/*func (client Client) Upload(request UploadRequest) (UploadResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}*/

//deprecated
func (client Client) SignForm(request SignFormRequest) SignFormResult {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) GetUploadToken(request GetUploadTokenRequest) (GetUploadTokenResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	return request.request()
}

func (client Client) PostObject(request PostObjectRequest) error {
	request.setConfig(client.Config)
	request.setConn(client.Conn)

	var policy = make(map[string]interface{})
	policy["version"] = "1.0"
	policy["expiration"] = time.Now().Add(3600 * time.Second).UTC().Format("20060102T150405Z")
	policy["bucket"] = request.bucket
	policy["key"] = request.object
	//下面非必传
	policy["content-md5"] = request.contentMD5
	policy["postobject_success_redirect"] = request.postobjectSuccessRedirect
	policy["postobject_success_status"] = request.postobjectSuccessStatus

	var getUploadToken = GetUploadTokenRequest{}
	getUploadToken.setConfig(client.Config)
	getUploadToken.setConn(client.Conn)
	getUploadToken.SetPolicy(policy)
	token, err := getUploadToken.request()
	if err != nil {
		return err
	}
	var params = make(map[string]interface{})
	params["key"] = request.object
	params["x-tss-security-token"] = token.Credentials.SecurityToken
	//file, _ := os.Open(request.resource)
	params["file"] = request.resource
	request.SetParams(params)
	return request.request()
}

func (client Client) IsObjectExist(request HeadObjectRequest) (HeadObjectResult, error) {
	request.setConfig(client.Config)
	request.setConn(client.Conn)
	return request.request()
}

/*func (client Client) SmartUpload(request SmartUpload) error {
	//1. 阿里云  阿里云中间件
	//2. 世纪互联  世纪互联中间件
	//3. 腾讯云  世纪互联中间件 - 直传腾讯云
	//4. 其他 世纪互联中间件 - 专线直传阿里云
	//5. 其他 世纪互联中间件 - 直传阿里云
	var err error
	request.setConfig(client.Config)
	request.setConn(client.Conn)
	request.setClient(client)
	switch request.idc {
	case IDC_ALIYUN_BJ_WANGXIAO:
		err = request.uploadAliyun()
		break;
	case IDC_SJHL:
		err = request.uploadSjhl()
		break;
	case IDC_TENCENT_BJ:
		err = request.uploadTencent()
		break;
	case IDC_OTHER:
		err = request.uploadOther()
		break;
	case IDC_ALIYUN_BJ_OTHER:
		err = request.uploadOther2()
		break;
	default:
		err = request.uploadSjhl()
		break;

	}
	return err
}*/
