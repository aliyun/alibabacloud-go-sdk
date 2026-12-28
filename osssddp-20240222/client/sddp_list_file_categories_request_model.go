// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListFileCategoriesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *SddpListFileCategoriesRequest
	GetBucketName() *string
	SetBucketRegionId(v string) *SddpListFileCategoriesRequest
	GetBucketRegionId() *string
	SetLang(v string) *SddpListFileCategoriesRequest
	GetLang() *string
}

type SddpListFileCategoriesRequest struct {
	// A compatibility parameter. The file category list is universal within the specified region. Passing this value does not filter the list by bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region to which the bucket belongs. Specify this region when you call the operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegionId *string `json:"BucketRegionId,omitempty" xml:"BucketRegionId,omitempty"`
	// The language for localizable text in the response. Common values include zh_cn for Simplified Chinese and en_us for English.
	//
	// example:
	//
	// zh_cn
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
}

func (s SddpListFileCategoriesRequest) String() string {
	return dara.Prettify(s)
}

func (s SddpListFileCategoriesRequest) GoString() string {
	return s.String()
}

func (s *SddpListFileCategoriesRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListFileCategoriesRequest) GetBucketRegionId() *string {
	return s.BucketRegionId
}

func (s *SddpListFileCategoriesRequest) GetLang() *string {
	return s.Lang
}

func (s *SddpListFileCategoriesRequest) SetBucketName(v string) *SddpListFileCategoriesRequest {
	s.BucketName = &v
	return s
}

func (s *SddpListFileCategoriesRequest) SetBucketRegionId(v string) *SddpListFileCategoriesRequest {
	s.BucketRegionId = &v
	return s
}

func (s *SddpListFileCategoriesRequest) SetLang(v string) *SddpListFileCategoriesRequest {
	s.Lang = &v
	return s
}

func (s *SddpListFileCategoriesRequest) Validate() error {
	return dara.Validate(s)
}
