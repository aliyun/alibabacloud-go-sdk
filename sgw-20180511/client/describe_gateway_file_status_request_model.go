// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilePath(v string) *DescribeGatewayFileStatusRequest
	GetFilePath() *string
	SetGatewayId(v string) *DescribeGatewayFileStatusRequest
	GetGatewayId() *string
	SetIndexId(v string) *DescribeGatewayFileStatusRequest
	GetIndexId() *string
	SetSecurityToken(v string) *DescribeGatewayFileStatusRequest
	GetSecurityToken() *string
}

type DescribeGatewayFileStatusRequest struct {
	// The path of the file.
	//
	// This parameter is required.
	//
	// example:
	//
	// sub/cptestfile****
	FilePath *string `json:"FilePath,omitempty" xml:"FilePath,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0004wacp5e4ll1542****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the file share. You can call the DescribeGatewayFileShares operation to obtain the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSalex-gx-nfs-1201****
	IndexId       *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DescribeGatewayFileStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileStatusRequest) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileStatusRequest) GetFilePath() *string {
	return s.FilePath
}

func (s *DescribeGatewayFileStatusRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DescribeGatewayFileStatusRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *DescribeGatewayFileStatusRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DescribeGatewayFileStatusRequest) SetFilePath(v string) *DescribeGatewayFileStatusRequest {
	s.FilePath = &v
	return s
}

func (s *DescribeGatewayFileStatusRequest) SetGatewayId(v string) *DescribeGatewayFileStatusRequest {
	s.GatewayId = &v
	return s
}

func (s *DescribeGatewayFileStatusRequest) SetIndexId(v string) *DescribeGatewayFileStatusRequest {
	s.IndexId = &v
	return s
}

func (s *DescribeGatewayFileStatusRequest) SetSecurityToken(v string) *DescribeGatewayFileStatusRequest {
	s.SecurityToken = &v
	return s
}

func (s *DescribeGatewayFileStatusRequest) Validate() error {
	return dara.Validate(s)
}
