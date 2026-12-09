package upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
)

const defaultS3Region = "auto"

const s3StreamUploadConcurrency = 1

const (
	StoreCatImages                 = "images"
	StoreCatShortVideo             = "shortvideo"
	StoreCatCMS                    = "cms"
	StoreCatExport                 = "export"
	StoreCatApkPromotionChannel    = "apk-promotion-channel"
	StoreCatPromotionChannelUrlApk = "promotion-channel-apk"
)

// S3ObjectInfo 云对象元信息(StoredName 为业务相对路径,不含环境 s3KeyPrefix)
type S3ObjectInfo struct {
	StoredName   string
	Size         int64
	LastModified time.Time
}

var (
	s3ClientMu  sync.Mutex
	s3Client    *s3.Client
	s3ClientKey string
	s3Bucket    string
)

func invalidateS3Client() {
	s3ClientMu.Lock()
	defer s3ClientMu.Unlock()
	s3Client = nil
	s3ClientKey = ""
	s3Bucket = ""
}

func s3Ready(snap *resourceCfgSnapshot) bool {
	if snap == nil || !snap.S3Enabled {
		return false
	}
	return snap.S3Endpoint != "" && snap.S3Bucket != "" && snap.S3AccessKeyId != "" && snap.S3SecretAccessKey != ""
}

func getS3Client() (*s3.Client, string, error) {
	snap := getResourceCfgCache()
	if !s3Ready(snap) {
		return nil, "", errors.New("s3 cfg incomplete")
	}
	// R2 / 多数 S3 兼容端点对 Region 无实质区分，固定 auto 即可（AWS SDK 仍要求非空）
	key := snap.S3Endpoint + "|" + defaultS3Region + "|" + snap.S3Bucket + "|" + snap.S3AccessKeyId + "|" + snap.S3SecretAccessKey
	s3ClientMu.Lock()
	defer s3ClientMu.Unlock()
	if s3Client != nil && s3ClientKey == key {
		return s3Client, s3Bucket, nil
	}
	endpoint := strings.TrimRight(snap.S3Endpoint, "/")
	// 若误把桶名写进 Endpoint(如 ...cloudflarestorage.com/1v1),只保留 scheme://host
	if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
		endpoint = u.Scheme + "://" + u.Host
	}
	client := s3.NewFromConfig(aws.Config{
		Region:      defaultS3Region,
		Credentials: credentials.NewStaticCredentialsProvider(snap.S3AccessKeyId, snap.S3SecretAccessKey, ""),
		// R2 不兼容 SDK 默认强制 CRC32 校验,否则 PutObject 常返回 401 Unauthorized
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
		o.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired
		o.ResponseChecksumValidation = aws.ResponseChecksumValidationWhenRequired
	})
	s3Client = client
	s3ClientKey = key
	s3Bucket = snap.S3Bucket
	return client, s3Bucket, nil
}

// objectKeyFromStored 业务相对路径 -> 桶内完整 Key(含环境前缀)
func objectKeyFromStored(storedName string) string {
	storedName = strings.Trim(strings.ReplaceAll(storedName, "\\", "/"), "/")
	if storedName == "" {
		return ""
	}
	prefix := strings.Trim(GetS3KeyPrefix(), "/")
	if prefix == "" {
		return storedName
	}
	if storedName == prefix || strings.HasPrefix(storedName, prefix+"/") {
		return storedName
	}
	return prefix + "/" + storedName
}

func joinStoreCategory(category, baseName string) string {
	baseName = strings.Trim(strings.ReplaceAll(baseName, "\\", "/"), "/")
	category = strings.Trim(strings.ReplaceAll(category, "\\", "/"), "/")
	if category == "" {
		return baseName
	}
	if baseName == "" {
		return category
	}
	return category + "/" + baseName
}

func contentTypeByExt(ext string) string {
	ext = strings.ToLower(ext)
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// putStreamToS3 上传长度未知的流。并发设为 1，将单次上传缓冲限制在最小 S3 分片范围。
func putStreamToS3(ctx context.Context, storedName string, body io.Reader) error {
	client, bucket, err := getS3Client()
	if err != nil {
		return err
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return errors.New("empty s3 object key")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	uploader := manager.NewUploader(client, func(u *manager.Uploader) {
		u.PartSize = manager.MinUploadPartSize
		u.Concurrency = s3StreamUploadConcurrency
	})
	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentTypeByExt(filepath.Ext(storedName))),
	})
	if err != nil {
		g.Log().Warningf(ctx, "s3 Upload stream failed key=%s err=%v", key, err)
		return err
	}
	return nil
}

// putSizedStreamToS3 上传长度已知的流，直接 PutObject，避免 Uploader 预读 5MB 分片。
func putSizedStreamToS3(ctx context.Context, storedName string, body io.Reader, size int64) error {
	client, bucket, err := getS3Client()
	if err != nil {
		return err
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return errors.New("empty s3 object key")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentTypeByExt(filepath.Ext(storedName))),
	})
	if err != nil {
		g.Log().Warningf(ctx, "s3 PutObject stream failed key=%s size=%d err=%v", key, size, err)
		return err
	}
	return nil
}

func putLocalFileToS3(storedName, localPath string) error {
	f, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return putSizedStreamToS3(context.Background(), storedName, f, info.Size())
}

func putBytesToS3(storedName string, data []byte) error {
	client, bucket, err := getS3Client()
	if err != nil {
		return err
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return errors.New("empty s3 object key")
	}
	ctx := gctx.New()
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String(contentTypeByExt(filepath.Ext(storedName))),
	})
	if err != nil {
		g.Log().Warningf(ctx, "s3 PutObject(bytes) failed key=%s err=%v", key, err)
		return err
	}
	return nil
}

func getObjectBytesFromS3(storedName string) ([]byte, error) {
	client, bucket, err := getS3Client()
	if err != nil {
		return nil, err
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return nil, errors.New("empty s3 object key")
	}
	ctx := gctx.New()
	out, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	return io.ReadAll(out.Body)
}

func deleteObjectFromS3(storedName string) {
	if !IsS3Enabled() || storedName == "" {
		return
	}
	client, bucket, err := getS3Client()
	if err != nil {
		g.Log().Warningf(gctx.New(), "s3 delete skip cfg err=%v name=%s", err, storedName)
		return
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return
	}
	ctx := context.Background()
	_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		g.Log().Warningf(ctx, "s3 DeleteObject failed key=%s err=%v", key, err)
	}
}

// PublishLocalFileToS3 将本地临时文件上传到云桶(CMS 导出写完后调用;成功后由调用方删本地)
func PublishLocalFileToS3(category, fileName, absPath string) error {
	if !IsS3Enabled() {
		return nil
	}
	stored := joinStoreCategory(category, fileName)
	return putLocalFileToS3(stored, absPath)
}

// BuildExportFileURL CMS 导出文件公开 URL
func BuildExportFileURL(fileName string) string {
	fileName = strings.Trim(strings.ReplaceAll(fileName, "\\", "/"), "/")
	if fileName == "" {
		return ""
	}
	if IsS3Enabled() {
		return GetUrlByName(joinStoreCategory(StoreCatExport, fileName))
	}
	return GetUrlByName(fileName)
}

// DeleteExportStored 删除导出云对象(开云桶时 TTL/主动删除走这里;本地由 fileexport 顺带清)
func DeleteExportStored(fileName string) {
	fileName = strings.Trim(strings.ReplaceAll(fileName, "\\", "/"), "/")
	if fileName == "" {
		return
	}
	deleteObjectFromS3(joinStoreCategory(StoreCatExport, fileName))
}

// PutStoredFileToS3 按业务相对路径上传本地文件到云桶(如 db backup)
func PutStoredFileToS3(storedName, localPath string) error {
	if !IsS3Enabled() {
		return errors.New("s3 disabled")
	}
	storedName = sanitizeStoredRelativePath(storedName)
	if storedName == "" {
		return errors.New("invalid stored name")
	}
	return putLocalFileToS3(storedName, localPath)
}

// DownloadStoredFileFromS3 将云对象下载到本地路径
func DownloadStoredFileFromS3(storedName, localPath string) error {
	if !IsS3Enabled() {
		return errors.New("s3 disabled")
	}
	storedName = sanitizeStoredRelativePath(storedName)
	if storedName == "" {
		return errors.New("invalid stored name")
	}
	client, bucket, err := getS3Client()
	if err != nil {
		return err
	}
	key := objectKeyFromStored(storedName)
	if key == "" {
		return errors.New("empty s3 object key")
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return err
	}
	ctx := gctx.New()
	out, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return err
	}
	defer out.Body.Close()
	f, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, out.Body)
	return err
}

// DeleteStoredFileFromS3 按业务相对路径删除云对象
func DeleteStoredFileFromS3(storedName string) {
	storedName = sanitizeStoredRelativePath(storedName)
	if storedName == "" {
		return
	}
	deleteObjectFromS3(storedName)
}

// ListStoredObjectsByPrefix 列出云桶中以 storedPrefix 开头的对象(StoredName 已去掉环境前缀)
func ListStoredObjectsByPrefix(storedPrefix string) ([]S3ObjectInfo, error) {
	if !IsS3Enabled() {
		return nil, errors.New("s3 disabled")
	}
	storedPrefix = strings.Trim(strings.ReplaceAll(storedPrefix, "\\", "/"), "/")
	if storedPrefix == "" {
		return nil, errors.New("empty prefix")
	}
	client, bucket, err := getS3Client()
	if err != nil {
		return nil, err
	}
	fullPrefix := objectKeyFromStored(storedPrefix)
	if fullPrefix != "" && !strings.HasSuffix(fullPrefix, "/") {
		fullPrefix += "/"
	}
	envPrefix := strings.Trim(GetS3KeyPrefix(), "/")
	ctx := gctx.New()
	var out []S3ObjectInfo
	var token *string
	for {
		resp, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket:            aws.String(bucket),
			Prefix:            aws.String(fullPrefix),
			ContinuationToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, obj := range resp.Contents {
			if obj.Key == nil {
				continue
			}
			key := strings.Trim(*obj.Key, "/")
			stored := key
			if envPrefix != "" && (key == envPrefix || strings.HasPrefix(key, envPrefix+"/")) {
				stored = strings.TrimPrefix(key, envPrefix+"/")
			}
			info := S3ObjectInfo{StoredName: stored, Size: aws.ToInt64(obj.Size)}
			if obj.LastModified != nil {
				info.LastModified = *obj.LastModified
			}
			out = append(out, info)
		}
		if !aws.ToBool(resp.IsTruncated) {
			break
		}
		token = resp.NextContinuationToken
	}
	return out, nil
}

// CopyStoredObject 把已有资源复制到另一条业务相对路径。开云桶走同桶 CopyObject，否则复制本地文件。
func CopyStoredObject(srcStored, dstStored string) error {
	srcStored = sanitizeStoredRelativePath(srcStored)
	dstStored = sanitizeStoredRelativePath(dstStored)
	if srcStored == "" || dstStored == "" || srcStored == dstStored {
		return errors.New("invalid stored name")
	}
	if IsS3Enabled() {
		return copyObjectInS3(srcStored, dstStored)
	}
	return copyLocalStored(srcStored, dstStored)
}

func copyLocalStored(srcStored, dstStored string) error {
	srcPath := localPathForStored(srcStored)
	dstPath := localPathForStored(dstStored)
	if srcPath == "" || dstPath == "" {
		return errors.New("invalid stored name")
	}
	src, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer src.Close()
	if err = os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return err
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dst.Close()
	_, err = io.Copy(dst, src)
	return err
}

func copyObjectInS3(srcStored, dstStored string) error {
	client, bucket, err := getS3Client()
	if err != nil {
		return err
	}
	srcKey := objectKeyFromStored(srcStored)
	dstKey := objectKeyFromStored(dstStored)
	if srcKey == "" || dstKey == "" {
		return errors.New("empty s3 object key")
	}
	ctx := gctx.New()
	_, err = client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(bucket),
		Key:        aws.String(dstKey),
		CopySource: aws.String(encodeCopySource(bucket, srcKey)),
	})
	if err != nil {
		g.Log().Warningf(ctx, "s3 CopyObject failed src=%s dst=%s err=%v", srcKey, dstKey, err)
	}
	return err
}

func encodeCopySource(bucket, key string) string {
	parts := strings.Split(key, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return url.PathEscape(bucket) + "/" + strings.Join(parts, "/")
}

// DeleteStoredPrefix 删除某一业务前缀下的对象。前缀至少两段，避免误删整桶或一级目录。
func DeleteStoredPrefix(storedPrefix string) (int, error) {
	storedPrefix = sanitizeStoredRelativePath(storedPrefix)
	parts := strings.Split(storedPrefix, "/")
	if len(parts) < 2 {
		return 0, errors.New("refuse delete prefix")
	}
	var n int
	var err error
	if IsS3Enabled() {
		n, err = deleteS3StoredPrefix(storedPrefix)
		if err != nil {
			return n, err
		}
	}
	localN, localErr := removeLocalStoredPrefix(storedPrefix)
	if !IsS3Enabled() {
		n += localN
	}
	if err == nil {
		err = localErr
	}
	return n, err
}

func deleteS3StoredPrefix(storedPrefix string) (int, error) {
	objs, err := ListStoredObjectsByPrefix(storedPrefix)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, obj := range objs {
		if obj.StoredName == "" {
			continue
		}
		deleteObjectFromS3(obj.StoredName)
		n++
	}
	return n, nil
}

func removeLocalStoredPrefix(storedPrefix string) (int, error) {
	root := filepath.Clean(GetStoragePath())
	if root == "" || root == "." {
		return 0, nil
	}
	dir := filepath.Clean(filepath.Join(root, filepath.FromSlash(storedPrefix)))
	rel, err := filepath.Rel(root, dir)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return 0, errors.New("refuse local prefix")
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	if !info.IsDir() {
		return 0, errors.New("stored prefix is not a directory")
	}
	n := 0
	_ = filepath.Walk(dir, func(_ string, walkInfo os.FileInfo, walkErr error) error {
		if walkErr == nil && walkInfo != nil && !walkInfo.IsDir() {
			n++
		}
		return nil
	})
	return n, os.RemoveAll(dir)
}
