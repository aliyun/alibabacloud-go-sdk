// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteStorageBundleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DeleteStorageBundleRequest
	GetSecurityToken() *string
	SetStorageBundleId(v string) *DeleteStorageBundleRequest
	GetStorageBundleId() *string
}

type DeleteStorageBundleRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the gateway cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// sb-0001b2otnkdxrige****
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
}

func (s DeleteStorageBundleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteStorageBundleRequest) GoString() string {
	return s.String()
}

func (s *DeleteStorageBundleRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteStorageBundleRequest) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DeleteStorageBundleRequest) SetSecurityToken(v string) *DeleteStorageBundleRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteStorageBundleRequest) SetStorageBundleId(v string) *DeleteStorageBundleRequest {
	s.StorageBundleId = &v
	return s
}

func (s *DeleteStorageBundleRequest) Validate() error {
	return dara.Validate(s)
}
