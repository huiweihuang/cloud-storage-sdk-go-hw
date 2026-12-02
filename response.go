package cloud_storage

import (
	"io"
	"net/http"
)

type (
	CloudStorageResponse struct {
		Code int                    `json:"code"`
		Msg  string                 `json:"msg"`
		Data map[string]interface{} `json:"data"`
	}

	ErrorResponse struct {
		Error ErrorMessage `json:"error"`
	}

	ErrorMessage struct {
		Error     string `json:"error"`
		Code      string `json:"code"`
		Message   string `json:"message"`
		Resource  string `json:"resource"`
		RequestId string `json:"requestId"`
	}
)

type (
	ListObjectsResult struct {
		IsTrancated    bool                              `json:"is_trancated"`
		Name           string                            `json:"name"`
		Prefix         string                            `json:"prefix"`
		Contents       []ListObjectsResultContent        `json:"contents"`
		Delimiter      string                            `json:"delimiter"`
		MaxKeys        int                               `json:"max_keys"`
		KeyCount       int                               `json:"key_count"`
		StartAfter     string                            `json:"start_after"`
		CommonPrefixes []ListObjectsResultCommonPrefixes `json:"common_prefixes"`
	}

	ListObjectsResultContent struct {
		Key          string `json:"key"`
		LastModified string `json:"last_modified"`
		Size         int    `json:"size"`
		Etag         string `json:"etag"`
	}

	ListObjectsResultCommonPrefixes struct {
		Prefix string `json:"prefix"`
	}

	GetBucketInfoResult struct {
		Name              string                    `json:"name"`
		CreatedAt         string                    `json:"created_at"`
		Owner             GetBucketInfoResultOwner  `json:"owner"`
		AccessControlList GetBucketInfoResultAccess `json:"access_control_list"`
	}

	GetBucketInfoResultOwner struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	}

	GetBucketInfoResultAccess struct {
		Global string `json:"global"`
	}

	CreateSchedulingUploadResult struct {
		UploadId       string            `json:"upload_id"`
		Filesystem     string            `json:"filesystem"`
		Method         string            `json:"method"`
		Location       string            `json:"location"`
		RequestHeaders map[string]string `json:"request_headers"`
	}
	CreateSchedulingPartUploadResult struct {
		UploadId       string            `json:"upload_id"`
		Filesystem     string            `json:"filesystem"`
		Method         string            `json:"method"`
		Location       string            `json:"location"`
		RequestHeaders map[string]string `json:"request_headers"`
	}
	CompleteSchedulingUploadResult struct {
		Bucket string `json:"bucket"`
		Object string `json:"key"`
		Etag   string `json:"etag"`
	}

	CompleteSchedulingMultipartUploadResult struct {
		Bucket string `json:"bucket"`
		Object string `json:"key"`
		Etag   string `json:"etag"`
	}

	UploadResult struct {
		ResponseHeaders http.Header   `json:"response_headers"`
		HttpStatus      int           `json:"http_status"`
		Body            io.ReadCloser `json:"body"`
	}

	CreateMultipartUploadResult struct {
		Bucket   string `json:"bucket"`
		Key      string `json:"key"`
		UploadId string `json:"upload_id"`
	}

	CreateSchedulingMultipartUploadResult struct {
		Bucket   string `json:"bucket"`
		Key      string `json:"key"`
		UploadId string `json:"upload_id"`
	}

	UploadPartResult struct {
		Etag       string `json:"etag"`
		PartNumber int64  `json:"part_number"`
	}

	SchedulingUploadPartResult struct {
		Response   SchedulingUploadPartResultResponse `json:"response"`
		PartNumber int64                              `json:"part_number"`
	}

	SchedulingUploadPartResultResponse struct {
		ResponseHeaders map[string]string `json:"response_headers"`
		HttpStatus      int               `json:"http_status"`
		Body            io.ReadCloser     `json:"body"`
	}

	CompleteMultipartUploadResult struct {
		Bucket string `json:"bucket"`
		Key    string `json:"key"`
		Etag   string `json:"etag"`
	}

	ListPartsResult struct {
		Bucket               string                 `json:"bucket"`
		Key                  string                 `json:"key"`
		UploadId             string                 `json:"upload_id"`
		PartNumberMarker     string                 `json:"part_number_marker"`
		NextPartNumberMarker string                 `json:"next_part_number_marker"`
		MaxParts             string                 `json:"max_parts"`
		IsTrancated          bool                   `json:"is_trancated"`
		Parts                []ListPartsResultParts `json:"parts"`
	}

	ListPartsResultParts struct {
		PartNumber   string `json:"part_number"`
		LastModified string `json:"last_modified"`
		Size         int    `json:"size"`
		Etag         string `json:"etag"`
	}

	ListSchedulingPartsResult struct {
		Bucket               string                          `json:"bucket"`
		Key                  string                          `json:"key"`
		UploadId             string                          `json:"upload_id"`
		PartNumberMarker     string                          `json:"part_number_marker"`
		NextPartNumberMarker string                          `json:"next_part_number_marker"`
		MaxParts             string                          `json:"max_parts"`
		IsTrancated          bool                            `json:"is_trancated"`
		Parts                []ListSchedulingPartsResultPart `json:"parts"`
	}

	ListSchedulingPartsResultPart struct {
		PartNumber   string `json:"part_number"`
		LastModified string `json:"last_modified"`
		Size         int    `json:"size"`
		Etag         string `json:"etag"`
	}
	/*UploadResult struct {
		Bucket string `json:"bucket"`
		Key    string `json:"key"`
		Etag   string `json:"etag"`
	}*/

	SignFormResult struct {
		FormInputs     map[string]interface{}
		FormAttributes map[string]string
	}

	GetUploadTokenResult struct {
		Credentials GetUploadTokenResultCredentials `json:"credentials"`
	}

	GetUploadTokenResultCredentials struct {
		AccessKeyId     string `json:"access_key_id"`
		AccessKeySecret string `json:"access_key_secret"`
		SecurityToken   string `json:"security_token"`
		Expiration      string `json:"expiration"`
	}

	SchedulingMultipartUploadResult struct {
	}

	HeadObjectResult struct {
		Header       http.Header `json:"header"`
		ResponseCode int `json:"response_code"`
		Exist        int `json:"exist"`
	}
)
