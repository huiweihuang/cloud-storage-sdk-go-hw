package cloud_storage

/*import (
	"errors"
	"net/http"
)

type (
	SmartUpload struct {
		conn     *Conn
		config   *Config
		bucket   string
		object   string
		resource interface{}
		idc      int
		checkMD5 bool
		client   Client
		partSize int64
	}
)

func (request *SmartUpload) setConn(conn *Conn) {
	request.conn = conn
}

func (request *SmartUpload) setConfig(config *Config) {
	request.config = config
}

func (request *SmartUpload) setClient(client Client) {
	request.client = client
}

func (request *SmartUpload) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *SmartUpload) SetObject(object string) {
	request.object = object
}

func (request *SmartUpload) SetResource(resource interface{}) {
	request.resource = resource
}

func (request *SmartUpload) SetCheckMD5(checkMD5 bool) {
	request.checkMD5 = checkMD5
}

func (request *SmartUpload) SetIdc(idc int) {
	request.idc = idc
}

func (request *SmartUpload) SetPartSize(partSize int64) {
	request.partSize = partSize
}

func (request *SmartUpload) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")
	}

	if request.resource == "" {
		return errors.New("resource can not be empty")
	}

	if request.idc < 1 || request.idc > 4 {
		return errors.New("idc invalid")
	}
	return nil
}

func (request *SmartUpload) processResponse(response *http.Response) error {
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

func (request *SmartUpload) uploadAliyun() error {
	uploadRequest := UploadRequest{
		conn:   request.conn,
		config: request.config,
	}

	uploadRequest.SetBucket(request.bucket)
	uploadRequest.SetObject(request.object)
	uploadRequest.SetCheckMD5(request.checkMD5)
	uploadRequest.SetResource(request.resource.(string))
	uploadRequest.SetPartSize(request.partSize)
	uploadRequest.config.ProxyHost = ""
	_, err := request.client.Upload(uploadRequest)
	return err
}

func (request *SmartUpload) uploadSjhl() error {
	uploadRequest := UploadRequest{
		conn:   request.conn,
		config: request.config,
	}
	uploadRequest.SetBucket(request.bucket)
	uploadRequest.SetObject(request.object)
	uploadRequest.SetCheckMD5(request.checkMD5)
	uploadRequest.SetResource(request.resource.(string))
	uploadRequest.SetPartSize(request.partSize)
	_, err := request.client.Upload(uploadRequest)
	return err
}

func (request *SmartUpload) uploadTencent() error {
	schedulingUploadRequest := SchedulingUploadRequest{
		conn:   request.conn,
		config: request.config,
	}
	schedulingUploadRequest.SetBucket(request.bucket)
	schedulingUploadRequest.SetObject(request.object)
	schedulingUploadRequest.SetResource(request.resource.(string))
	schedulingUploadRequest.SetPlatform(PLATFORM_TENCENT)
	schedulingUploadRequest.SetPartSize(request.partSize)
	_, err := request.client.SchedulingUpload(schedulingUploadRequest)
	return err
}

func (request *SmartUpload) uploadOther() error {
	schedulingUploadRequest := SchedulingUploadRequest{
		conn:   request.conn,
		config: request.config,
	}
	schedulingUploadRequest.SetBucket(request.bucket)
	schedulingUploadRequest.SetObject(request.object)
	schedulingUploadRequest.SetResource(request.resource.(string))
	schedulingUploadRequest.SetIsVpc(NOT_VPC)
	schedulingUploadRequest.SetPartSize(request.partSize)
	_, err := request.client.SchedulingUpload(schedulingUploadRequest)
	return err
}

func (request *SmartUpload) uploadOther2() error {
	schedulingUploadRequest := SchedulingUploadRequest{
		conn:   request.conn,
		config: request.config,
	}
	schedulingUploadRequest.SetBucket(request.bucket)
	schedulingUploadRequest.SetObject(request.object)
	schedulingUploadRequest.SetResource(request.resource.(string))
	schedulingUploadRequest.SetPlatform(PLATFORM_ALIYUN)
	schedulingUploadRequest.SetIsVpc(VPC)
	schedulingUploadRequest.SetPartSize(request.partSize)
	_, err := request.client.SchedulingUpload(schedulingUploadRequest)
	return err
}*/
