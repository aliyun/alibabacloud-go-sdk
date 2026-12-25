// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayBlockVolumesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayBlockVolumesRequest
	GetGatewayId() *string
	SetIndexId(v string) *DescribeGatewayBlockVolumesRequest
	GetIndexId() *string
	SetRefresh(v bool) *DescribeGatewayBlockVolumesRequest
	GetRefresh() *bool
	SetSecurityToken(v string) *DescribeGatewayBlockVolumesRequest
	GetSecurityToken() *string
}

type DescribeGatewayBlockVolumesRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000dt67z4ijngqvh***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The index ID. If this parameter is left empty, the configurations of all iSCSI gateway volumes on the gateway are enumerated.
	//
	// example:
	//
	// alex-or2020010816***
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// Specifies whether to forcibly refresh the cache. Valid values:
	//
	// - true (default): yes.
	//
	// - false: no.
	//
	// example:
	//
	// true
	Refresh       *bool   `json:"Refresh,omitempty" xml:"Refresh,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayBlockVolumesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayBlockVolumesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayBlockVolumesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayBlockVolumesRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *DescribeGatewayBlockVolumesRequest) GetRefresh() *bool {
	return s.Refresh
}

func (s *DescribeGatewayBlockVolumesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayBlockVolumesRequest) SetGatewayId(v string) *DescribeGatewayBlockVolumesRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesRequest) SetIndexId(v string) *DescribeGatewayBlockVolumesRequest {
	s.IndexId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesRequest) SetRefresh(v bool) *DescribeGatewayBlockVolumesRequest {
	s.Refresh = &v
	return s
}

func (s *DescribeGatewayBlockVolumesRequest) SetSecurityToken(v string) *DescribeGatewayBlockVolumesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayBlockVolumesRequest) Validate() error {
	return dara.Validate(s)
}
