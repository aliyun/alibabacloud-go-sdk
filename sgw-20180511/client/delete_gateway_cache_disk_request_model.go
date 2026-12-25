// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayCacheDiskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCacheId(v string) *DeleteGatewayCacheDiskRequest
	GetCacheId() *string
	SetGatewayId(v string) *DeleteGatewayCacheDiskRequest
	GetGatewayId() *string
	SetLocalFilePath(v string) *DeleteGatewayCacheDiskRequest
	GetLocalFilePath() *string
	SetSecurityToken(v string) *DeleteGatewayCacheDiskRequest
	GetSecurityToken() *string
}

type DeleteGatewayCacheDiskRequest struct {
	// The ID of the cache disk. You can obtain the ID by calling the DescribeGatewayCaches operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// d-bp1dcnq8zldree6ok***
	CacheId *string `json:"CacheId,omitempty" xml:"CacheId,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3580031y***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The internal device name of the cache disk. You can obtain the name by calling the DescribeGatewayCaches operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// /dev/vdb
	LocalFilePath *string `json:"LocalFilePath,omitempty" xml:"LocalFilePath,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteGatewayCacheDiskRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayCacheDiskRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayCacheDiskRequest) GetCacheId() *string {
	return s.CacheId
}

func (s *DeleteGatewayCacheDiskRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayCacheDiskRequest) GetLocalFilePath() *string {
	return s.LocalFilePath
}

func (s *DeleteGatewayCacheDiskRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewayCacheDiskRequest) SetCacheId(v string) *DeleteGatewayCacheDiskRequest {
	s.CacheId = &v
	return s
}

func (s *DeleteGatewayCacheDiskRequest) SetGatewayId(v string) *DeleteGatewayCacheDiskRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayCacheDiskRequest) SetLocalFilePath(v string) *DeleteGatewayCacheDiskRequest {
	s.LocalFilePath = &v
	return s
}

func (s *DeleteGatewayCacheDiskRequest) SetSecurityToken(v string) *DeleteGatewayCacheDiskRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewayCacheDiskRequest) Validate() error {
	return dara.Validate(s)
}
