// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayFileSharesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetForce(v bool) *DeleteGatewayFileSharesRequest
	GetForce() *bool
	SetGatewayId(v string) *DeleteGatewayFileSharesRequest
	GetGatewayId() *string
	SetIndexId(v string) *DeleteGatewayFileSharesRequest
	GetIndexId() *string
	SetSecurityToken(v string) *DeleteGatewayFileSharesRequest
	GetSecurityToken() *string
}

type DeleteGatewayFileSharesRequest struct {
	// Specifies whether to force delete the file share. Valid values:
	//
	// - true: Force deletes the file share even if data synchronization is incomplete. Use this option with caution.
	//
	// - false (default): Does not delete the file share if data synchronization is incomplete.
	//
	// example:
	//
	// false
	Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbv****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the file share. You can call the DescribeGatewayFileShares operation to query the IDs of file shares.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSalex***
	IndexId       *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteGatewayFileSharesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayFileSharesRequest) GoString() string {
	return s.String()
}

func (s *DeleteGatewayFileSharesRequest) GetForce() *bool {
	return s.Force
}

func (s *DeleteGatewayFileSharesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *DeleteGatewayFileSharesRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *DeleteGatewayFileSharesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteGatewayFileSharesRequest) SetForce(v bool) *DeleteGatewayFileSharesRequest {
	s.Force = &v
	return s
}

func (s *DeleteGatewayFileSharesRequest) SetGatewayId(v string) *DeleteGatewayFileSharesRequest {
	s.GatewayId = &v
	return s
}

func (s *DeleteGatewayFileSharesRequest) SetIndexId(v string) *DeleteGatewayFileSharesRequest {
	s.IndexId = &v
	return s
}

func (s *DeleteGatewayFileSharesRequest) SetSecurityToken(v string) *DeleteGatewayFileSharesRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteGatewayFileSharesRequest) Validate() error {
	return dara.Validate(s)
}
