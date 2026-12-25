// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeStorageBundleRequest
	GetSecurityToken() *string
	SetStorageBundleId(v string) *DescribeStorageBundleRequest
	GetStorageBundleId() *string
}

type DescribeStorageBundleRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The ID of the gateway cluster.
	//
	// This parameter is required.
	//
	// example:
	//
	// sb-0007y2889yyxkuqov***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
}

func (s DescribeStorageBundleRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundleRequest) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundleRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeStorageBundleRequest) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeStorageBundleRequest) SetSecurityToken(v string) *DescribeStorageBundleRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeStorageBundleRequest) SetStorageBundleId(v string) *DescribeStorageBundleRequest {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeStorageBundleRequest) Validate() error {
	return dara.Validate(s)
}
