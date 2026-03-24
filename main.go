package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

const (
	AccessKeyID     = "xxxxxx"
	AccessKeySecret = "xxxxxxxxx"
	Region          = "cn-shanghai"
	BucketName      = "shanyulong"
	ExpireHours     = 2
)

func main() {
	localfile := flag.String("file", "", "要上传的文件路径")
	ossKey := flag.String("key", "", "OSS存储路径，默认为tem/<文件名_时间戳>.<ext>")
	flag.Parse()

	if *localfile == "" {
		flag.Usage()
		log.Fatal("错误：-file参数不能为空")
	}

	if _, err := os.Stat(*localfile); os.IsNotExist(err) {
		log.Fatalf("文件不存在：%s", *localfile)
	}

	targetKey := *ossKey
	if targetKey == "" {
		fileName := filepath.Base(*localfile)
		ext := filepath.Ext(fileName)
		name := fileName[:len(fileName)-len(ext)]
		targetKey = fmt.Sprintf("tem/%s_%s%s", name, time.Now().Format("20060102_150405"), ext)
	}

	provider := credentials.NewStaticCredentialsProvider(AccessKeyID, AccessKeySecret)
	cfg := oss.LoadDefaultConfig().WithCredentialsProvider(provider).WithRegion(Region)
	client := oss.NewClient(cfg)
	log.Print("oss client init success")

	putRequest := &oss.PutObjectRequest{
		Bucket:       oss.Ptr(BucketName),
		Key:          oss.Ptr(targetKey),
		StorageClass: oss.StorageClassStandard,
		Metadata: map[string]string{
			"hello": "world",
		},
	}

	_, err := client.PutObjectFromFile(context.TODO(), putRequest, *localfile)

	if err != nil {
		log.Fatalf("oss client put object error: %v", err)
	}
	//log.Printf("oss client put result is %v", result)

	presignResult, err := client.Presign(context.TODO(), &oss.GetObjectRequest{
		Bucket: oss.Ptr(BucketName),
		Key:    oss.Ptr(targetKey),
	},
		oss.PresignExpires(time.Hour*ExpireHours),
	)
	if err != nil {
		log.Fatalf("oss client put object error: %v", err)
	}
	log.Printf("文件下载链接（%d小时内有效）：%s", ExpireHours, presignResult.URL)

}
