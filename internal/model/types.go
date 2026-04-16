package model

import "time"

// BucketMeta Bucket 元数据
type BucketMeta struct {
	Name        string    `json:"name"`
	CreateTime  time.Time `json:"create_time"`
	Owner       string    `json:"owner"`
	ACL         string    `json:"acl"` // private, public-read
	ObjectCount int64     `json:"object_count"`
	TotalSize   int64     `json:"total_size"`
}

// ObjectMeta 对象元数据
type ObjectMeta struct {
	Bucket      string            `json:"bucket"`
	Key         string            `json:"key"`
	Size        int64             `json:"size"`
	ContentType string            `json:"content_type"`
	ETag        string            `json:"etag"` // MD5
	StoragePath string            `json:"storage_path"`
	CreateTime  time.Time         `json:"create_time"`
	ModifyTime  time.Time         `json:"modify_time"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	VersionID   string            `json:"version_id,omitempty"`
}

// MultipartUpload 分片上传
type MultipartUpload struct {
	UploadID string     `json:"upload_id"`
	Bucket   string     `json:"bucket"`
	Key      string     `json:"key"`
	InitTime time.Time  `json:"init_time"`
	Parts    []PartInfo `json:"parts"`
}

// PartInfo 分片信息
type PartInfo struct {
	PartNumber int    `json:"part_number"`
	ETag       string `json:"etag"`
	Size       int64  `json:"size"`
	Path       string `json:"path"`
}

// ListObjectsResult 列举结果
type ListObjectsResult struct {
	Bucket      string        `json:"bucket"`
	Prefix      string        `json:"prefix,omitempty"`
	Objects     []*ObjectMeta `json:"objects"`
	Count       int           `json:"count"`
	IsTruncated bool          `json:"is_truncated"`
}
