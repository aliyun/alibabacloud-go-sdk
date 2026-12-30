// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateLakeStorageShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *CreateLakeStorageShrinkRequest
	GetClientToken() *string
	SetDBClusterId(v string) *CreateLakeStorageShrinkRequest
	GetDBClusterId() *string
	SetDescription(v string) *CreateLakeStorageShrinkRequest
	GetDescription() *string
	SetPermissionsShrink(v string) *CreateLakeStorageShrinkRequest
	GetPermissionsShrink() *string
	SetRegionId(v string) *CreateLakeStorageShrinkRequest
	GetRegionId() *string
}

type CreateLakeStorageShrinkRequest struct {
	// The client token for idempotency. If the same token is used for requests with different parameters, the IdempotentParameterMismatch error is returned.
	//
	// example:
	//
	// b2cd****3efg
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The instance ID of the ADB instance to which the lake storage is attached.
	//
	// example:
	//
	// amv-******
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The description of the lake storage.
	//
	// example:
	//
	// test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// When you create a lake storage, permissions are automatically granted to the Resource Access Management (RAM) users and the Alibaba Cloud account that perform the operation. You can use this parameter to increase additional authorizations for the Alibaba Cloud account.
	//
	// example:
	//
	// [{"Account":"1234567890123456","Read":true,"Type":"CUSTOMER","Write":true}]
	PermissionsShrink *string `json:"Permissions,omitempty" xml:"Permissions,omitempty"`
	// RegionId
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateLakeStorageShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateLakeStorageShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateLakeStorageShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateLakeStorageShrinkRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CreateLakeStorageShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateLakeStorageShrinkRequest) GetPermissionsShrink() *string {
	return s.PermissionsShrink
}

func (s *CreateLakeStorageShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateLakeStorageShrinkRequest) SetClientToken(v string) *CreateLakeStorageShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateLakeStorageShrinkRequest) SetDBClusterId(v string) *CreateLakeStorageShrinkRequest {
	s.DBClusterId = &v
	return s
}

func (s *CreateLakeStorageShrinkRequest) SetDescription(v string) *CreateLakeStorageShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateLakeStorageShrinkRequest) SetPermissionsShrink(v string) *CreateLakeStorageShrinkRequest {
	s.PermissionsShrink = &v
	return s
}

func (s *CreateLakeStorageShrinkRequest) SetRegionId(v string) *CreateLakeStorageShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateLakeStorageShrinkRequest) Validate() error {
	return dara.Validate(s)
}
