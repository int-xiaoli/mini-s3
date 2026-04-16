package model

import "errors"

var (
	ErrBucketAlreadyExists = errors.New("bucket already exists")
	ErrBucketNotFound      = errors.New("bucket not found")
	ErrObjectNotFound      = errors.New("object not found")
	ErrInvalidKey          = errors.New("invalid key")
	ErrUploadNotFound      = errors.New("multipart upload not found")
	ErrInvalidPartNumber   = errors.New("invalid part number")
)
