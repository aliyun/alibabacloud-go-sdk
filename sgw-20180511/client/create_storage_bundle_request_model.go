// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateStorageBundleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackendBucketRegionId(v string) *CreateStorageBundleRequest
	GetBackendBucketRegionId() *string
	SetDescription(v string) *CreateStorageBundleRequest
	GetDescription() *string
	SetName(v string) *CreateStorageBundleRequest
	GetName() *string
	SetSecurityToken(v string) *CreateStorageBundleRequest
	GetSecurityToken() *string
}

type CreateStorageBundleRequest struct {
	// The region where the gateway cluster resides. You can call the DescribeRegions operation to obtain valid region IDs.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	BackendBucketRegionId *string `json:"BackendBucketRegionId,omitempty" xml:"BackendBucketRegionId,omitempty"`
	// The description of the gateway cluster. The description can be up to 128 characters in length.
	//
	// example:
	//
	// For testing
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the gateway cluster. The name must be 1 to 60 characters in length, and can contain letters, Chinese characters, digits, periods (.), underscores (_), and hyphens (-). It must start with a letter or a Chinese character.
	//
	// This parameter is required.
	//
	// example:
	//
	// alex-123***
	Name          *string `json:"Name,omitempty" xml:"Name,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s CreateStorageBundleRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateStorageBundleRequest) GoString() string {
	return s.String()
}

func (s *CreateStorageBundleRequest) GetBackendBucketRegionId() *string {
	return s.BackendBucketRegionId
}

func (s *CreateStorageBundleRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateStorageBundleRequest) GetName() *string {
	return s.Name
}

func (s *CreateStorageBundleRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateStorageBundleRequest) SetBackendBucketRegionId(v string) *CreateStorageBundleRequest {
	s.BackendBucketRegionId = &v
	return s
}

func (s *CreateStorageBundleRequest) SetDescription(v string) *CreateStorageBundleRequest {
	s.Description = &v
	return s
}

func (s *CreateStorageBundleRequest) SetName(v string) *CreateStorageBundleRequest {
	s.Name = &v
	return s
}

func (s *CreateStorageBundleRequest) SetSecurityToken(v string) *CreateStorageBundleRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateStorageBundleRequest) Validate() error {
	return dara.Validate(s)
}
