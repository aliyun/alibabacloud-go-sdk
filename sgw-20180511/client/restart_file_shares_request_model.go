// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartFileSharesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *RestartFileSharesRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *RestartFileSharesRequest
	GetSecurityToken() *string
	SetShareProtocol(v string) *RestartFileSharesRequest
	GetShareProtocol() *string
}

type RestartFileSharesRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The type of file sharing. Valid values:
	//
	// - SMB
	//
	// - NFS
	//
	// This parameter is required.
	//
	// example:
	//
	// NFS
	ShareProtocol *string `json:"ShareProtocol,omitempty" xml:"ShareProtocol,omitempty"`
}

func (s RestartFileSharesRequest) String() string {
	return dara.Prettify(s)
}

func (s RestartFileSharesRequest) GoString() string {
	return s.String()
}

func (s *RestartFileSharesRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *RestartFileSharesRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *RestartFileSharesRequest) GetShareProtocol() *string {
	return s.ShareProtocol
}

func (s *RestartFileSharesRequest) SetGatewayId(v string) *RestartFileSharesRequest {
	s.GatewayId = &v
	return s
}

func (s *RestartFileSharesRequest) SetSecurityToken(v string) *RestartFileSharesRequest {
	s.SecurityToken = &v
	return s
}

func (s *RestartFileSharesRequest) SetShareProtocol(v string) *RestartFileSharesRequest {
	s.ShareProtocol = &v
	return s
}

func (s *RestartFileSharesRequest) Validate() error {
	return dara.Validate(s)
}
