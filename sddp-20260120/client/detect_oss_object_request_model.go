// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectOssObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *DetectOssObjectRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *DetectOssObjectRequest
	GetBucketRegionId() *string
	SetLang(v string) *DetectOssObjectRequest
	GetLang() *string
	SetObjectKey(v string) *DetectOssObjectRequest
	GetObjectKey() *string
	SetResultId(v string) *DetectOssObjectRequest
	GetResultId() *string
	SetTemplateId(v int64) *DetectOssObjectRequest
	GetTemplateId() *int64
}

type DetectOssObjectRequest struct {
	// The name of the OSS bucket where the target object is located. Specify only the bucket name. Keep it consistent with the value used during submission when querying.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the region where the bucket is located. It must be the same as the region where the API is called. Use the region used during task submission when querying.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-zhangjiakou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language of the request. Valid values: zh_cn for Simplified Chinese and en_us for American English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The full name of the object in the bucket, including the directory prefix. The name is case-sensitive. Do not add oss:// or the bucket name. Keep it consistent with the value used during submission when querying.
	//
	// This parameter is required.
	//
	// example:
	//
	// examples/devices.csv
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The ID of the detection result. Omit this parameter when submitting a new task. When querying, specify the ResultId returned by the first call. Do not specify RequestId.
	//
	// example:
	//
	// 832bce4f-2bb5-40cb-9777-b4502ac955af
	ResultId *string `json:"ResultId,omitempty" xml:"ResultId,omitempty"`
	// The ID of the detection template. This parameter is required during submission and must be a positive integer. You can call ListTemplates, select a template available to the current account from the returned Items, and specify its Id. You can omit this parameter when querying. If specified, it must be the same as the value used during submission.
	//
	// example:
	//
	// 10
	TemplateId *int64 `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s DetectOssObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s DetectOssObjectRequest) GoString() string {
	return s.String()
}

func (s *DetectOssObjectRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *DetectOssObjectRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *DetectOssObjectRequest) GetLang() *string {
	return s.Lang
}

func (s *DetectOssObjectRequest) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *DetectOssObjectRequest) GetResultId() *string {
	return s.ResultId
}

func (s *DetectOssObjectRequest) GetTemplateId() *int64 {
	return s.TemplateId
}

func (s *DetectOssObjectRequest) SetBucketName(v string) *DetectOssObjectRequest {
	s.BucketName = &v
	return s
}

func (s *DetectOssObjectRequest) SetBucketRegionId(v string) *DetectOssObjectRequest {
	s.BucketRegionId = &v
	return s
}

func (s *DetectOssObjectRequest) SetLang(v string) *DetectOssObjectRequest {
	s.Lang = &v
	return s
}

func (s *DetectOssObjectRequest) SetObjectKey(v string) *DetectOssObjectRequest {
	s.ObjectKey = &v
	return s
}

func (s *DetectOssObjectRequest) SetResultId(v string) *DetectOssObjectRequest {
	s.ResultId = &v
	return s
}

func (s *DetectOssObjectRequest) SetTemplateId(v int64) *DetectOssObjectRequest {
	s.TemplateId = &v
	return s
}

func (s *DetectOssObjectRequest) Validate() error {
	return dara.Validate(s)
}
