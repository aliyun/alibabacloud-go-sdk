// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayCacheDiskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCacheDiskCategory(v string) *CreateGatewayCacheDiskRequest
	GetCacheDiskCategory() *string
	SetCacheDiskSizeInGB(v int64) *CreateGatewayCacheDiskRequest
	GetCacheDiskSizeInGB() *int64
	SetGatewayId(v string) *CreateGatewayCacheDiskRequest
	GetGatewayId() *string
	SetPerformanceLevel(v string) *CreateGatewayCacheDiskRequest
	GetPerformanceLevel() *string
	SetSecurityToken(v string) *CreateGatewayCacheDiskRequest
	GetSecurityToken() *string
}

type CreateGatewayCacheDiskRequest struct {
	// The type of the cache disk. Only ESSDs are supported. Set the value to cloud_essd.
	//
	// example:
	//
	// cloud_essd
	CacheDiskCategory *string `json:"CacheDiskCategory,omitempty" xml:"CacheDiskCategory,omitempty"`
	// The capacity of the cache disk. Unit: GB. The capacity requirements for the cache disk are as follows:
	//
	// - For a Basic Edition gateway, the cache disk capacity ranges from 40 GB to 4,096 GB.
	//
	// - For a Standard Edition gateway, the cache disk capacity ranges from 40 GB to 8,192 GB.
	//
	// - For an Enhanced Edition or Performance Edition gateway, the cache disk capacity ranges from 40 GB to 32,768 GB.
	//
	// - If CacheDiskCategory is set to cloud_essd and PerformanceLevel is set to PL2, the minimum cache disk capacity is 461 GB.
	//
	// - If CacheDiskCategory is set to cloud_essd and PerformanceLevel is set to PL3, the minimum cache disk capacity is 1,261 GB.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100
	CacheDiskSizeInGB *int64 `json:"CacheDiskSizeInGB,omitempty" xml:"CacheDiskSizeInGB,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The performance level of the ESSD. This parameter is required when CacheDiskCategory is set to cloud_essd. Valid values:
	//
	// - PL1
	//
	// - PL2
	//
	// - PL3
	//
	// example:
	//
	// PL1
	PerformanceLevel *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	SecurityToken    *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s CreateGatewayCacheDiskRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayCacheDiskRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayCacheDiskRequest) GetCacheDiskCategory() *string {
	return s.CacheDiskCategory
}

func (s *CreateGatewayCacheDiskRequest) GetCacheDiskSizeInGB() *int64 {
	return s.CacheDiskSizeInGB
}

func (s *CreateGatewayCacheDiskRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayCacheDiskRequest) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *CreateGatewayCacheDiskRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewayCacheDiskRequest) SetCacheDiskCategory(v string) *CreateGatewayCacheDiskRequest {
	s.CacheDiskCategory = &v
	return s
}

func (s *CreateGatewayCacheDiskRequest) SetCacheDiskSizeInGB(v int64) *CreateGatewayCacheDiskRequest {
	s.CacheDiskSizeInGB = &v
	return s
}

func (s *CreateGatewayCacheDiskRequest) SetGatewayId(v string) *CreateGatewayCacheDiskRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayCacheDiskRequest) SetPerformanceLevel(v string) *CreateGatewayCacheDiskRequest {
	s.PerformanceLevel = &v
	return s
}

func (s *CreateGatewayCacheDiskRequest) SetSecurityToken(v string) *CreateGatewayCacheDiskRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewayCacheDiskRequest) Validate() error {
	return dara.Validate(s)
}
