package cloud_storage
/*
import (
	"errors"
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
		fileSize int64
		partSize int64
	}
)

func (request *UploadRequest) setConn(conn *Conn) {
	request.conn = conn
}

func (request *UploadRequest) setConfig(config *Config) {
	request.config = config
}

func (request *UploadRequest) SetResource(resource string) {
	request.resource = resource
}

func (request *UploadRequest) SetCheckMD5(checkMD5 bool) {
	request.checkMD5 = checkMD5
}

func (request *UploadRequest) SetPartSize(partSize int64) {
	request.partSize = partSize
}

func (request *UploadRequest) getFileSize() int64 {
	if request.fileSize == 0 {
		file, err := os.Open(request.resource)
		if err != nil {
			return 0
		}
		defer file.Close()
		request.fileSize = tryGetFileSize(file)
	}
	return request.fileSize
}

func (request *UploadRequest) SetBucket(bucket string) {
	request.bucket = bucket
}

func (request *UploadRequest) SetObject(object string) {
	request.object = object
}

func (request *UploadRequest) validator() error {
	if request.bucket == "" {
		return errors.New("bucket can not be empty")
	}

	if request.object == "" {
		return errors.New("object can not be empty")

	}

	if request.resource == "" {
		return errors.New("resource can not be empty")
	}

	return nil
}

func (request *UploadRequest) request() (UploadResult, error) {
	var result = UploadResult{}
	fileSize := request.getFileSize()
	if request.partSize == 0 {
		request.partSize = int64(20 * 1024 * 1024)
	}
	partSize := request.partSize
	if fileSize <= partSize {
		request := PutObjectRequest{
			conn:     request.conn,
			config:   request.config,
			bucket:   request.bucket,
			object:   request.object,
			resource: request.resource,
		}
		err := request.request()
		return result, err
	} else {
		createRequest := CreateMultipartUploadRequest{
			conn:   request.conn,
			config: request.config,
			bucket: request.bucket,
			object: request.object,
		}
		createResult, err := createRequest.request()
		if err != nil {
			return result, err
		}

		i := int64(1)
		var partsResult []UploadPartResult
		for offset := int64(0); offset < fileSize; offset = offset + partSize {
			uploadRequest := UploadPartRequest{
				conn:       request.conn,
				config:     request.config,
				bucket:     request.bucket,
				object:     request.object,
				uploadId:   createResult.UploadId,
				resource:   request.resource,
				checkMD5:   request.checkMD5,
				partNumber: i,
				length:     partSize,
				offset:     offset,
			}
			partResult, err := uploadRequest.request()
			if err != nil {
				abortRequest := AbortMultipartUploadRequest{
					conn:     request.conn,
					config:   request.config,
					bucket:   request.bucket,
					object:   request.object,
					uploadId: createResult.UploadId,
				}
				_ = abortRequest.request()
				return result, err
			}
			partResult.PartNumber = i
			partsResult = append(partsResult, partResult)
			i++
		}

		completeRequest := CompleteMultipartUploadRequest{
			conn:     request.conn,
			config:   request.config,
			bucket:   request.bucket,
			object:   request.object,
			uploadId: createResult.UploadId,
			body:     partsResult,
		}

		completeResult, err := completeRequest.request()
		if err == nil {
			result = UploadResult(completeResult)
		}
		return result, err
	}
}*/
