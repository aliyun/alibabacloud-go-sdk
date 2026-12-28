// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOssBucketRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *ListOssBucketRequest
	GetBucketName() *string
	SetLang(v string) *ListOssBucketRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *ListOssBucketRequest
	GetResourceDirectoryAccountId() *int64
	SetSource(v string) *ListOssBucketRequest
	GetSource() *string
}

type ListOssBucketRequest struct {
	// The name of the bucket.
	//
	// example:
	//
	// iboxpublic****
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// Specifies the language type for requests and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// en
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The business source. Valid values:
	//
	// - **OSS**: OSS.
	//
	// - **NAS**: NAS.
	//
	// example:
	//
	// OSS
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
}

func (s ListOssBucketRequest) String() string {
	return dara.Prettify(s)
}

func (s ListOssBucketRequest) GoString() string {
	return s.String()
}

func (s *ListOssBucketRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *ListOssBucketRequest) GetLang() *string {
	return s.Lang
}

func (s *ListOssBucketRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListOssBucketRequest) GetSource() *string {
	return s.Source
}

func (s *ListOssBucketRequest) SetBucketName(v string) *ListOssBucketRequest {
	s.BucketName = &v
	return s
}

func (s *ListOssBucketRequest) SetLang(v string) *ListOssBucketRequest {
	s.Lang = &v
	return s
}

func (s *ListOssBucketRequest) SetResourceDirectoryAccountId(v int64) *ListOssBucketRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListOssBucketRequest) SetSource(v string) *ListOssBucketRequest {
	s.Source = &v
	return s
}

func (s *ListOssBucketRequest) Validate() error {
	return dara.Validate(s)
}
