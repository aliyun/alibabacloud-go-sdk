// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyStorageBundleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ModifyStorageBundleRequest
	GetDescription() *string
	SetName(v string) *ModifyStorageBundleRequest
	GetName() *string
	SetSecurityToken(v string) *ModifyStorageBundleRequest
	GetSecurityToken() *string
	SetStorageBundleId(v string) *ModifyStorageBundleRequest
	GetStorageBundleId() *string
}

type ModifyStorageBundleRequest struct {
	// The description of the gateway cluster. The description cannot exceed 128 characters in length.
	//
	// example:
	//
	// For testing
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The name of the gateway cluster. The name must be 1 to 60 characters in length. It can contain letters, Chinese characters, digits, periods (.), underscores (_), and hyphens (-). The name must start with a letter or a Chinese character.
	//
	// This parameter is required.
	//
	// example:
	//
	// alex-123***
	Name          *string `json:"Name,omitempty" xml:"Name,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the gateway cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// sb-000ibk4xrlr03qrjr***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
}

func (s ModifyStorageBundleRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyStorageBundleRequest) GoString() string {
	return s.String()
}

func (s *ModifyStorageBundleRequest) GetDescription() *string {
	return s.Description
}

func (s *ModifyStorageBundleRequest) GetName() *string {
	return s.Name
}

func (s *ModifyStorageBundleRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *ModifyStorageBundleRequest) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *ModifyStorageBundleRequest) SetDescription(v string) *ModifyStorageBundleRequest {
	s.Description = &v
	return s
}

func (s *ModifyStorageBundleRequest) SetName(v string) *ModifyStorageBundleRequest {
	s.Name = &v
	return s
}

func (s *ModifyStorageBundleRequest) SetSecurityToken(v string) *ModifyStorageBundleRequest {
	s.SecurityToken = &v
	return s
}

func (s *ModifyStorageBundleRequest) SetStorageBundleId(v string) *ModifyStorageBundleRequest {
	s.StorageBundleId = &v
	return s
}

func (s *ModifyStorageBundleRequest) Validate() error {
	return dara.Validate(s)
}
