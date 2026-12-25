// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOssScanConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *GetOssScanConfigRequest
	GetBucketName() *string
	SetId(v string) *GetOssScanConfigRequest
	GetId() *string
	SetResourceDirectoryAccountId(v int64) *GetOssScanConfigRequest
	GetResourceDirectoryAccountId() *int64
}

type GetOssScanConfigRequest struct {
	// The name of the bucket. You must specify at least one of BucketName and Id. If neither is specified, the API returns InvalidBucketName (HTTP 400).
	//
	// example:
	//
	// iboxpublic****
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the policy.
	//
	// example:
	//
	// 1
	Id                         *string `json:"Id,omitempty" xml:"Id,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s GetOssScanConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOssScanConfigRequest) GoString() string {
	return s.String()
}

func (s *GetOssScanConfigRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *GetOssScanConfigRequest) GetId() *string {
	return s.Id
}

func (s *GetOssScanConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetOssScanConfigRequest) SetBucketName(v string) *GetOssScanConfigRequest {
	s.BucketName = &v
	return s
}

func (s *GetOssScanConfigRequest) SetId(v string) *GetOssScanConfigRequest {
	s.Id = &v
	return s
}

func (s *GetOssScanConfigRequest) SetResourceDirectoryAccountId(v int64) *GetOssScanConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetOssScanConfigRequest) Validate() error {
	return dara.Validate(s)
}
