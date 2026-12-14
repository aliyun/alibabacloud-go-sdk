// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomProxyServerRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOfficeSiteId(v string) *DeleteCustomProxyServerRequest
	GetOfficeSiteId() *string
	SetOfficeSiteRegion(v string) *DeleteCustomProxyServerRequest
	GetOfficeSiteRegion() *string
	SetProxyId(v string) *DeleteCustomProxyServerRequest
	GetProxyId() *string
}

type DeleteCustomProxyServerRequest struct {
	// The ID of the office network where the custom proxy is located.
	//
	// example:
	//
	// cn-hangzhou+dir-363353****
	OfficeSiteId *string `json:"OfficeSiteId,omitempty" xml:"OfficeSiteId,omitempty"`
	// The region ID of the office network where the custom proxy is located.
	//
	// example:
	//
	// cn-hangzhou
	OfficeSiteRegion *string `json:"OfficeSiteRegion,omitempty" xml:"OfficeSiteRegion,omitempty"`
	// The ID of the proxy.
	//
	// example:
	//
	// pxy-0jl0****************
	ProxyId *string `json:"ProxyId,omitempty" xml:"ProxyId,omitempty"`
}

func (s DeleteCustomProxyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomProxyServerRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomProxyServerRequest) GetOfficeSiteId() *string {
	return s.OfficeSiteId
}

func (s *DeleteCustomProxyServerRequest) GetOfficeSiteRegion() *string {
	return s.OfficeSiteRegion
}

func (s *DeleteCustomProxyServerRequest) GetProxyId() *string {
	return s.ProxyId
}

func (s *DeleteCustomProxyServerRequest) SetOfficeSiteId(v string) *DeleteCustomProxyServerRequest {
	s.OfficeSiteId = &v
	return s
}

func (s *DeleteCustomProxyServerRequest) SetOfficeSiteRegion(v string) *DeleteCustomProxyServerRequest {
	s.OfficeSiteRegion = &v
	return s
}

func (s *DeleteCustomProxyServerRequest) SetProxyId(v string) *DeleteCustomProxyServerRequest {
	s.ProxyId = &v
	return s
}

func (s *DeleteCustomProxyServerRequest) Validate() error {
	return dara.Validate(s)
}
