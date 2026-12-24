// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpGetBucketInfoRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpGetBucketInfoRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpGetBucketInfoRequest
	GetLang() *string
}

type SddpGetBucketInfoRequest struct {
	// The name of the OSS bucket.
	//
	// This parameter is required.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The region hint used to query bucket metadata. If you omit this parameter, the region where the service is deployed is used.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language for localizable text in the response. Common values are zh_cn (Simplified Chinese) and en_us (English).
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpGetBucketInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketInfoRequest) GoString() string {
	return s.String()
}

func (s *SddpGetBucketInfoRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpGetBucketInfoRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpGetBucketInfoRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpGetBucketInfoRequest) SetBucketName(v string) *SddpGetBucketInfoRequest {
	s.BucketName = &v
	return s
}

func (s *SddpGetBucketInfoRequest) SetBucketRegionId(v string) *SddpGetBucketInfoRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpGetBucketInfoRequest) SetLang(v string) *SddpGetBucketInfoRequest {
	s.Lang = &v
	return s
}

func (s *SddpGetBucketInfoRequest) Validate() error {
	return dara.Validate(s)
}
