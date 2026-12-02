package cloud_storage

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"testing"
	"time"
)

var host = "upload.example.com"
var aki = os.Getenv("CLOUD_STORAGE_ACCESS_KEY_ID")
var aks = os.Getenv("CLOUD_STORAGE_ACCESS_KEY_SECRET")

func TestClientCreateBucket(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	createBucketRequest := CreateBucketRequest{}
	createBucketRequest.SetBucket("go-sdk-not-exist")
	createBucketRequest.SetAcl("private")
	err = client.CreateBucket(createBucketRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestClientGetBucketInfo(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}
	getBucketInfoRequest := GetBucketInfoRequest{}
	getBucketInfoRequest.SetBucket("go-sdk-not-exist")
	info, err := client.GetBucketInfo(getBucketInfoRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info)
}

func TestClientDeleteBucket(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	deleteBucketRequest := DeleteBucketRequest{}
	deleteBucketRequest.SetBucket("go-sdk-not-exist")
	err = client.DeleteBucket(deleteBucketRequest)

	if err != nil {
		t.Error(err)
	}
}
func TestClientListObjects(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	listObjectsRequest := ListObjectsRequest{}
	listObjectsRequest.SetBucket("go-sdk-1")
	listObjectsRequest.SetMaxKeys("10")
	listObjectsRequest.SetStartAfter("")
	listObjectsRequest.SetPrefix("/")
	info, err := client.ListObjects(listObjectsRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info)

}
func TestClientPutObject(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	putObjectRequest := PutObjectRequest{}
	putObjectRequest.SetBucket("go-sdk-1")
	putObjectRequest.SetObject("test-go-put5M-md5")
	putObjectRequest.SetResource("/www/data/5M")
	putObjectRequest.SetCheckMD5(true)

	err = client.PutObject(putObjectRequest)
	if err != nil {
		t.Error(err)
	}

}

func TestClientPutObject2(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	resource, err := os.Open("/www/data/5M")
	if err != nil {
		t.Error(err)
	}
	content, err := ioutil.ReadAll(resource)
	if err != nil {
		t.Error(err)
	}
	putObjectRequest := PutObjectRequest{}
	putObjectRequest.SetBucket("go-sdk-1")
	putObjectRequest.SetObject("test-go-put5M-content")
	putObjectRequest.SetResource(content)
	putObjectRequest.SetCheckMD5(true)

	err = client.PutObject(putObjectRequest)
	if err != nil {
		t.Error(err)
	}

}

func TestClientPutObject3(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	resource, err := os.Open("/www/data/5M")
	if err != nil {
		t.Error(err)
	}
	putObjectRequest := PutObjectRequest{}
	putObjectRequest.SetBucket("go-sdk-1")
	putObjectRequest.SetObject("test-go-put5M-content")
	putObjectRequest.SetResource(resource)
	putObjectRequest.SetCheckMD5(true)

	err = client.PutObject(putObjectRequest)
	if err != nil {
		t.Error(err)
	}

}

func TestClientPutObjectNotMD5(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	putObjectRequest := PutObjectRequest{}
	putObjectRequest.SetBucket("go-sdk-1")
	putObjectRequest.SetObject("test-go-put5M")
	putObjectRequest.SetResource("/www/data/5M")
	putObjectRequest.SetCheckMD5(false)

	err = client.PutObject(putObjectRequest)
	if err != nil {
		t.Error(err)
	}

}

func TestClientGetObject(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	getObjectRequest := GetObjectRequest{}
	getObjectRequest.SetBucket("go-sdk-1")
	getObjectRequest.SetObject("test-go-put5M")
	file, err := client.GetObject(getObjectRequest)
	if err != nil {
		t.Error(err)
	}

	tempFile, err := ioutil.TempFile(os.TempDir(), "test-put5M")
	if err != nil {
		t.Error(err)
	}
	size, err := io.Copy(tempFile, file)
	if err != nil {
		t.Error(err)
	}
	t.Log(size)

	size, err = tempFile.Seek(0, os.SEEK_SET)
	if err != nil {
		t.Error(err)
	}
	t.Log(size)

	err = tempFile.Close()
	if err != nil {
		t.Error(err)
	}
}
func TestClientDeleteObject(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	deleteObjectRequest := DeleteObjectRequest{}
	deleteObjectRequest.SetBucket("go-sdk-1")
	deleteObjectRequest.SetObject("test-go-put5M")
	err = client.DeleteObject(deleteObjectRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestClientMultipartUpload(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	createMultipartUploadRequest := CreateMultipartUploadRequest{}
	createMultipartUploadRequest.SetBucket("go-sdk-1")
	createMultipartUploadRequest.SetObject("test-go-multipart")

	info, err := client.CreateMultipartUpload(createMultipartUploadRequest)
	if err != nil {
		t.Error(err)
	}

	t.Log(info)

	uploadPartRequest := UploadPartRequest{}
	uploadPartRequest.SetBucket("go-sdk-1")
	uploadPartRequest.SetObject("test-go-multipart")
	uploadPartRequest.SetResource("/www/data/50M")
	uploadPartRequest.SetCheckMD5(true)
	uploadPartRequest.SetOffset(1024)
	uploadPartRequest.SetLength(5 * 1024 * 1024)
	uploadPartRequest.SetPartNumber(1)
	uploadPartRequest.SetUploadId(info.UploadId)
	info2, err := client.UploadPart(uploadPartRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info2)

	listPartsRequest := ListPartsRequest{}
	listPartsRequest.SetBucket("go-sdk-1")
	listPartsRequest.SetObject("test-go-multipart")
	listPartsRequest.SetUploadId(info.UploadId)
	listPartsRequest.SetMaxParts(10)
	listPartsRequest.SetPartNumberMarker(0)
	info3, err := client.ListParts(listPartsRequest)

	if err != nil {
		t.Error(err)
	}
	t.Log(info3)

	abortMultipartUploadRequest := AbortMultipartUploadRequest{}
	abortMultipartUploadRequest.SetBucket("go-sdk-1")
	abortMultipartUploadRequest.SetObject("test-go-multipart")
	abortMultipartUploadRequest.SetUploadId(info.UploadId)
	err = client.AbortMultipartUpload(abortMultipartUploadRequest)

	if err != nil {
		t.Error(err)
	}
}

func TestClientMultipartUpload2(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	createMultipartUploadRequest := CreateMultipartUploadRequest{}
	createMultipartUploadRequest.SetBucket("go-sdk-1")
	createMultipartUploadRequest.SetObject("test-go-multipart-normal")

	info, err := client.CreateMultipartUpload(createMultipartUploadRequest)
	if err != nil {
		t.Error(err)
	}

	t.Log(info)

	var body []UploadPartResult
	i := int64(1)
	partSize := int64(15 * 1024 * 1024)

	file, err := os.Open("/www/data/50M")
	if err != nil {
		t.Error(err)
	}
	fileSize := tryGetFileSize(file)
	err = file.Close()
	if err != nil {
		t.Error(err)
	}

	for offset := int64(0); offset < fileSize; offset = offset + partSize {
		uploadPartRequest := UploadPartRequest{}
		uploadPartRequest.SetBucket("go-sdk-1")
		uploadPartRequest.SetObject("test-go-multipart-normal")
		uploadPartRequest.SetResource("/home/vagrant/www.zip")
		uploadPartRequest.SetCheckMD5(false)
		uploadPartRequest.SetOffset(offset)
		uploadPartRequest.SetLength(partSize)
		uploadPartRequest.SetPartNumber(i)
		uploadPartRequest.SetUploadId(info.UploadId)
		info2, err := client.UploadPart(uploadPartRequest)
		if err != nil {
			t.Error(err)
		}

		info2.PartNumber = i
		i = i + 1
		body = append(body, info2)
		t.Log(info2)
	}

	completeMultipartUploadRequest := CompleteMultipartUploadRequest{}
	completeMultipartUploadRequest.SetBucket("go-sdk-1")
	completeMultipartUploadRequest.SetObject("test-go-multipart-normal")
	completeMultipartUploadRequest.SetUploadId(info.UploadId)
	completeMultipartUploadRequest.SetBody(body)
	info3, err := client.CompleteMultipartUpload(completeMultipartUploadRequest)

	if err != nil {
		t.Error(err)
	}
	t.Log(info3)

}

func TestClientUploadSmall(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}
	uploadRequest := UploadRequest{}
	uploadRequest.SetBucket("go-sdk-1")
	uploadRequest.SetObject("test-go-multipart-upload-small")
	uploadRequest.SetCheckMD5(false)
	uploadRequest.SetResource("/www/data/1M")
	info, err := client.Upload(uploadRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info)

}

func TestClientUploadLarge(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}
	uploadRequest := UploadRequest{}
	uploadRequest.SetBucket("go-sdk-1")
	uploadRequest.SetObject("test-go-multipart-upload-large")
	uploadRequest.SetCheckMD5(true)
	uploadRequest.SetResource("/home/vagrant/www.zip")
	info, err := client.Upload(uploadRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info)

}

func TestClientSchedulingUpload(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	createSchedulingUploadRequest := CreateSchedulingUploadRequest{}
	createSchedulingUploadRequest.SetBucket("go-sdk-1")
	createSchedulingUploadRequest.SetObject("test-go-sheduling-upload-empty")
	file, err := os.Open("/www/data/5M")
	if err != nil {
		t.Error(err)
	}

	md5, err := calcMD5(file, true)
	if err != nil {
		t.Error(err)
	}

	createSchedulingUploadRequest.SetContentMD5(md5)

	info, err := client.CreateSchedulingUpload(createSchedulingUploadRequest)
	if err != nil {
		t.Error(err)
	}

	t.Log(info)

	completeSchedulingUploadRequest := CompleteSchedulingUploadRequest{}
	completeSchedulingUploadRequest.SetBucket("go-sdk-1")
	completeSchedulingUploadRequest.SetObject("test-go-sheduling-upload-empty")
	completeSchedulingUploadRequest.SetUploadId(info.UploadId)

	var body = make(map[string]interface{})
	var subBody = make(map[string]string)
	subBody["Content-Type"] = "json"
	body["http_status"] = "500"
	body["response_headers"] = subBody
	completeSchedulingUploadRequest.SetBody(body)

	info2, err := client.CompleteSchedulingUpload(completeSchedulingUploadRequest)
	if err != nil {
		t.Error(err)
	}
	t.Log(info2)
}

func TestClientSchedulingAll(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	request := CreateSchedulingMultipartUploadRequest{}
	request.SetBucket("go-sdk-1")
	request.SetObject("test-go-sheduling-upload-all")
	info, err := client.CreateSchedulingMultipartUpload(request)
	t.Log(info)
	if err != nil {
		t.Error(err)
	}

	createSchedulingPartUploadRequest := CreateSchedulingPartUploadRequest{
		conn:       client.Conn,
		config:     client.Config,
		bucket:     request.bucket,
		object:     request.object,
		uploadId:   info.UploadId,
		partNumber: 1,
	}
	createSchedulingPartUploadResult, err := createSchedulingPartUploadRequest.request()
	if err != nil {
		t.Error()
	}
	t.Log(createSchedulingPartUploadResult)

	uploadPartRequest := SchedulingUploadPartRequest{
		conn:     client.Conn,
		config:   client.Config,
		resource: "/www/data/10M",
		length:   8 * 1024 * 1024,
		offset:   10,
		params:   createSchedulingPartUploadResult,
	}
	partResult, err := uploadPartRequest.request()

	if err != nil {
		t.Error()
	}
	t.Log(partResult)

	request2 := ListSchedulingPartsRequest{}
	request2.SetBucket("go-sdk-1")
	request2.SetObject("test-go-sheduling-upload-all")
	request2.SetPartNumberMarker(0)
	request2.SetMaxParts(2)
	request2.SetUploadId(info.UploadId)
	info2, err := client.ListSchedulingParts(request2)
	fmt.Println(info2)
	t.Log(info2)
	if err != nil {
		t.Error(err)
	}

}

func TestClientGetUploadToken(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	getUploadTokenRequest := GetUploadTokenRequest{}

	var policy = make(map[string]interface{})
	policy["version"] = "1.0"
	policy["expiration"] = time.Now().Add(3600 * time.Second).UTC().Format("20060102T150405Z")
	policy["bucket"] = "go-sdk-1"
	policy["key"] = "test-go-getToken"
	//下面非必传
	policy["prefix"] = false
	policy["override"] = false
	policy["content-type"] = ""
	policy["content-length-range"] = ""
	policy["content-md5"] = ""
	policy["postobject_success_redirect"] = ""
	policy["postobject_success_status"] = 200

	getUploadTokenRequest.SetPolicy(policy)
	getUploadTokenRequest.SetDurationSeconds(3600 * time.Second)
	info, err := client.GetUploadToken(getUploadTokenRequest)

	if err != nil {
		t.Error(err)
	}

	t.Log(info)

}

func TestClientPostObject(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	postObjectRequest := PostObjectRequest{}
	postObjectRequest.SetBucket("go-sdk-1")
	postObjectRequest.SetObject("test-go-PostObject")
	postObjectRequest.SetResource("/www/data/10M") //传文件路径
	postObjectRequest.SetPostobjectSuccessRedirect("http://localhost:9999")
	postObjectRequest.SetPostobjectSuccessStatus(200)
	err = client.PostObject(postObjectRequest)
	if err != nil {
		t.Error(err)
	}
}
func TestUploadIDC1Small(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10), SetLogLevel(Debug))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{
		conn:   client.Conn,
		config: client.Config,
	}
	UploadRequest.SetIDC(IDC_OTHER)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-1small")
	UploadRequest.SetResource("/www/data/50M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}
func TestUploadIDC1Large(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_ALIYUN_BJ_WANGXIAO)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-1large")
	UploadRequest.SetResource("/www/data/50M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}
func TestUploadIDC2Small(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_SJHL)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-2small")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC2Large(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_SJHL)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-2large")
	UploadRequest.SetResource("/www/data/50M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}
func TestUploadIDC3Small(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{
		conn:   client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_TENCENT_BJ)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-3mall")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC3Large(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10), SetIDC(IDC_TENCENT_BJ))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_TENCENT_BJ)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-3large")
	UploadRequest.SetResource("/www/data/50M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC4Large(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_OTHER)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-4large")
	UploadRequest.SetResource("/www/data/50M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC4Small(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(50))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_OTHER)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-4small")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC5Small(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_ALIYUN_BJ_OTHER)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-5small")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestUploadIDC5Large(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := UploadRequest{conn: client.Conn,
		config: client.Config}
	UploadRequest.SetIDC(IDC_OTHER)
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-retry511")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	_, err = client.Upload(UploadRequest)
	if err != nil {
		t.Error(err)
	}
}

func TestIsObjectExist(t *testing.T) {
	client, err := NewStorageClient(aki, aks, SetHost(host), SetTimeout(10))
	if err != nil {
		t.Error(err)
	}

	UploadRequest := HeadObjectRequest{}
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUplod-5large")
	UploadRequest.SetIfModifiedSince("Sun, 30 Aug 2020 13:09:50 GMT") //传文件路径
	info, err := client.IsObjectExist(UploadRequest)
	if err != nil {
		t.Error(err)
	}
	fmt.Println(info)
}

/*var expires int64 = 86400
  	var conditions []interface{}
  	var c1 = make(map[string]string)
  	var c2 = make(map[string]string)
  	c1["key"] = "t1.txt"
  	c2["bucket"] = "go-sdk-1"
  	var c3 []string
  	c3 = append(c3, "start-withs")
  	c3 = append(c3, "t1.txt")
  	c3 = append(c3, "eric")

  	conditions = append(conditions, c1)
  	conditions = append(conditions, c2)
  	conditions = append(conditions, c3)

  	var userFormInputs = make(map[string]interface{})
  	userFormInputs["key"] = "t1.txt"
  	signFormRequest := SignFormRequest{}
  	signFormRequest.SetBucket("go-sdk-1")
  	signFormRequest.SetConditions(conditions)
  	signFormRequest.SetUserFormInputs(userFormInputs)
  	signFormRequest.SetExpires(expires)
  	infoo := client.SignForm(signFormRequest)
  	fmt.Println(infoo)

  	fmt.Println("---------SignFormRequest -----------")
  /*

  	getPreSignedUrlRequest := GetPreSignedUrlRequest{}
  	getPreSignedUrlRequest.SetBucket("go-sdk-1")
  	getPreSignedUrlRequest.SetObject("new1.txt")
  	getPreSignedUrlRequest.SetHeaders(nil)
  	getPreSignedUrlRequest.SetExpires("86400")
  	params := client.GetPreSignedUrl(getPreSignedUrlRequest)
  	fmt.Println(params)

  	fmt.Println("---------GetPreSignedUrl -----------")

*/
