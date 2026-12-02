package main

import (
	"fmt"
	"os"

	cloud_storage "github.com/huiweihuang/cloud-storage-sdk-go-hw/v3"
)

var aki = os.Getenv("CLOUD_STORAGE_ACCESS_KEY_ID")
var aks = os.Getenv("CLOUD_STORAGE_ACCESS_KEY_SECRET")

func main() {

	//for i := 0; i < 50; i++ {
	test()

	//}

	//	time.Sleep(20 * time.Second)

}

func test() {

	client, err := cloud_storage.NewStorageClient(aki, aks, cloud_storage.SetIDC(cloud_storage.IDC_SJHL))
	if err != nil {
		fmt.Println(err)
	}

	UploadRequest := cloud_storage.UploadRequest{}
	UploadRequest.SetBucket("go-sdk-1")
	UploadRequest.SetObject("test-go-smartUpload-1small")
	UploadRequest.SetResource("/www/data/1M") //传文件路径
	info, err := client.Upload(UploadRequest)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(info)
}
