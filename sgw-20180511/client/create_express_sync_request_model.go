// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateExpressSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBucketName(v string) *CreateExpressSyncRequest
	GetBucketName() *string
	SetBucketPrefix(v string) *CreateExpressSyncRequest
	GetBucketPrefix() *string
	SetBucketRegion(v string) *CreateExpressSyncRequest
	GetBucketRegion() *string
	SetDescription(v string) *CreateExpressSyncRequest
	GetDescription() *string
	SetName(v string) *CreateExpressSyncRequest
	GetName() *string
	SetSecurityToken(v string) *CreateExpressSyncRequest
	GetSecurityToken() *string
}

type CreateExpressSyncRequest struct {
	// The name of the bucket. Take note of the following items:
	//
	// - A synchronization group can be associated with only one OSS bucket. All changes made to the data in the bucket are synchronized to the local client.
	//
	// - If you have not created any shares connected to the OSS bucket, create a share between the file gateway and the OSS bucket first.
	//
	// This parameter is required.
	//
	// example:
	//
	// sgw-test***
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The subdirectory of the bucket. If you want to synchronize data changes in a specific subdirectory of the bucket, specify the subdirectory.
	//
	// example:
	//
	// test***
	BucketPrefix *string `json:"BucketPrefix,omitempty" xml:"BucketPrefix,omitempty"`
	// The region where the OSS bucket resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BucketRegion *string `json:"BucketRegion,omitempty" xml:"BucketRegion,omitempty"`
	// The description of the express synchronization group. The description can be up to 255 characters in length.
	//
	// example:
	//
	// Synchronization group test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the express synchronization group. The name must be 1 to 128 characters in length, and can contain letters, Chinese characters, digits, periods (.), underscores (_), and hyphens (-). It must start with a letter or a Chinese character.
	//
	// This parameter is required.
	//
	// example:
	//
	// alex-tb***
	Name          *string `json:"Name,omitempty" xml:"Name,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s CreateExpressSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateExpressSyncRequest) GoString() string {
	return s.String()
}

func (s *CreateExpressSyncRequest) GetBucketName() *string {
	return s.BucketName
}

func (s *CreateExpressSyncRequest) GetBucketPrefix() *string {
	return s.BucketPrefix
}

func (s *CreateExpressSyncRequest) GetBucketRegion() *string {
	return s.BucketRegion
}

func (s *CreateExpressSyncRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateExpressSyncRequest) GetName() *string {
	return s.Name
}

func (s *CreateExpressSyncRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateExpressSyncRequest) SetBucketName(v string) *CreateExpressSyncRequest {
	s.BucketName = &v
	return s
}

func (s *CreateExpressSyncRequest) SetBucketPrefix(v string) *CreateExpressSyncRequest {
	s.BucketPrefix = &v
	return s
}

func (s *CreateExpressSyncRequest) SetBucketRegion(v string) *CreateExpressSyncRequest {
	s.BucketRegion = &v
	return s
}

func (s *CreateExpressSyncRequest) SetDescription(v string) *CreateExpressSyncRequest {
	s.Description = &v
	return s
}

func (s *CreateExpressSyncRequest) SetName(v string) *CreateExpressSyncRequest {
	s.Name = &v
	return s
}

func (s *CreateExpressSyncRequest) SetSecurityToken(v string) *CreateExpressSyncRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateExpressSyncRequest) Validate() error {
	return dara.Validate(s)
}
