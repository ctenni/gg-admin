package tool

import (
	"context"
	"github.com/minio/minio-go/v7"
	"github.com/zeromicro/go-zero/core/logx"
	"io"
	"os"
	"time"
)

func MinIOInitBucket(minioClient *minio.Client, bucketName string, ctx context.Context) (path string, err error) {
	location := time.Now().Format(time.DateOnly)
	path = bucketName + "/" + location
	//err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: location})
	err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	if err != nil {
		// Check to see if we already own this bucket (which happens if you run this twice)
		exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
		if errBucketExists == nil && exists {
			logx.Info("bucketName already own ", bucketName)
			return
		} else {
			return "", err
		}
	} else {
		logx.Info("Successfully bucketName created", bucketName)
	}
	return
}

func MinIoFPutObject(minioClient *minio.Client, ctx context.Context, bucketName string, uploadFileNewName string, uploadFilePath string, contentType string) (info minio.UploadInfo, err error) {
	// Upload the test file with FPutObject
	//专门用于从本地文件系统上传文件。支持5T大文件
	info, err = minioClient.FPutObject(ctx, bucketName, uploadFileNewName, uploadFilePath, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		logx.Error(err)
	}
	logx.Info("Successfully uploaded ", uploadFileNewName, info.Size)
	return
}
func MinIOPutObjectReader(minioClient *minio.Client, ctx context.Context, bucketName string, uploadFileNewName string, uploadFile io.Reader, objectSize int64, contentType string) (info minio.UploadInfo, err error) {
	//适用于从任何实现了 io.Reader 接口的对象中读取数据并上传。
	info, err = minioClient.PutObject(ctx, bucketName, uploadFileNewName, uploadFile, objectSize, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		logx.Error(err)
	}
	logx.Info("Successfully uploaded ", uploadFileNewName, info.Size)
	return
}
func MinIOPutObject(minioClient *minio.Client, ctx context.Context, bucketName string, uploadFileNewName string, uploadFile *os.File, objectSize int64, contentType string) (info minio.UploadInfo, err error) {
	//适用于从任何实现了 io.Reader 接口的对象中读取数据并上传。
	info, err = minioClient.PutObject(ctx, bucketName, uploadFileNewName, uploadFile, objectSize, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		logx.Error(err)
	}
	logx.Info("Successfully uploaded ", uploadFileNewName, info.Size)
	return
}
