// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileSharesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *DescribeGatewayFileSharesRequest
	GetGatewayId() *string
	SetIndexId(v string) *DescribeGatewayFileSharesRequest
	GetIndexId() *string
	SetRefresh(v bool) *DescribeGatewayFileSharesRequest
	GetRefresh() *bool
	SetSecurityToken(v string) *DescribeGatewayFileSharesRequest
	GetSecurityToken() *string
}

type DescribeGatewayFileSharesRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the file sharing. If this field is empty, the configuration information of all file sharing on the gateway is enumerated.
	//
	// example:
	//
	// NFSd-million
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// Specifies whether the Refresh Cache is forcibly executed. Default value: false.
	//
	// example:
	//
	// true
	Refresh       *bool   `json:"Refresh,omitempty" xml:"Refresh,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayFileSharesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileSharesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileSharesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayFileSharesRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *DescribeGatewayFileSharesRequest) GetRefresh() *bool {
	return s.Refresh
}

func (s *DescribeGatewayFileSharesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayFileSharesRequest) SetGatewayId(v string) *DescribeGatewayFileSharesRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayFileSharesRequest) SetIndexId(v string) *DescribeGatewayFileSharesRequest {
	s.IndexId = &v
	return s
}

func (s *DescribeGatewayFileSharesRequest) SetRefresh(v bool) *DescribeGatewayFileSharesRequest {
	s.Refresh = &v
	return s
}

func (s *DescribeGatewayFileSharesRequest) SetSecurityToken(v string) *DescribeGatewayFileSharesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayFileSharesRequest) Validate() error {
	return dara.Validate(s)
}
