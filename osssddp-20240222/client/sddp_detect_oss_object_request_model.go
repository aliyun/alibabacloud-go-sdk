// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDetectOssObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpDetectOssObjectRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpDetectOssObjectRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpDetectOssObjectRequest
	GetLang() *string
	SetObjectKey(v string) *SddpDetectOssObjectRequest
	GetObjectKey() *string
	SetResultId(v string) *SddpDetectOssObjectRequest
	GetResultId() *string
}

type SddpDetectOssObjectRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region to which the bucket belongs. Select this region when you call the operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language of the localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The full name of the object, including the directory prefix. The object key is case-sensitive.
	//
	// This parameter is required.
	//
	// example:
	//
	// reports/2026/summary.pdf
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// Omit this parameter when you submit a task for the first time. When you query the results, specify the ResultId returned by the submit operation.
	//
	// example:
	//
	// 6ba7b811-9dad-41d1-80b4-00c04fd430c8
	ResultId *string `json:"ResultId,omitempty" xml:"ResultId,omitempty"`
}

func (s SddpDetectOssObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpDetectOssObjectRequest) GoString() string {
	return s.String()
}

func (s *SddpDetectOssObjectRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpDetectOssObjectRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpDetectOssObjectRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpDetectOssObjectRequest) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *SddpDetectOssObjectRequest) GetResultId() *string {
	return s.ResultId
}

func (s *SddpDetectOssObjectRequest) SetBucketName(v string) *SddpDetectOssObjectRequest {
	s.BucketName = &v
	return s
}

func (s *SddpDetectOssObjectRequest) SetBucketRegionId(v string) *SddpDetectOssObjectRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpDetectOssObjectRequest) SetLang(v string) *SddpDetectOssObjectRequest {
	s.Lang = &v
	return s
}

func (s *SddpDetectOssObjectRequest) SetObjectKey(v string) *SddpDetectOssObjectRequest {
	s.ObjectKey = &v
	return s
}

func (s *SddpDetectOssObjectRequest) SetResultId(v string) *SddpDetectOssObjectRequest {
	s.ResultId = &v
	return s
}

func (s *SddpDetectOssObjectRequest) Validate() error {
	return dara.Validate(s)
}
