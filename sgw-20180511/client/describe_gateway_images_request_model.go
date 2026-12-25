// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayImagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSecurityToken(v string) *DescribeGatewayImagesRequest
	GetSecurityToken() *string
	SetType(v string) *DescribeGatewayImagesRequest
	GetType() *string
}

type DescribeGatewayImagesRequest struct {
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The type of the gateway. Valid values:
	//
	// - File: file gateway.
	//
	// - Iscsi: block gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// File
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeGatewayImagesRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayImagesRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayImagesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayImagesRequest) GetType() *string {
	return s.Type
}

func (s *DescribeGatewayImagesRequest) SetSecurityToken(v string) *DescribeGatewayImagesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayImagesRequest) SetType(v string) *DescribeGatewayImagesRequest {
	s.Type = &v
	return s
}

func (s *DescribeGatewayImagesRequest) Validate() error {
	return dara.Validate(s)
}
