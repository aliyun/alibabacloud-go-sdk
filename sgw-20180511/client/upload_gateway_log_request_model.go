// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUploadGatewayLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *UploadGatewayLogRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *UploadGatewayLogRequest
	GetSecurityToken() *string
}

type UploadGatewayLogRequest struct {
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0001xv7je3031yzun***
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s UploadGatewayLogRequest) String() string {
	return dara.Prettify(s)
}

func (s UploadGatewayLogRequest) GoString() string {
	return s.String()
}

func (s *UploadGatewayLogRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UploadGatewayLogRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *UploadGatewayLogRequest) SetGatewayId(v string) *UploadGatewayLogRequest {
	s.GatewayId = &v
	return s
}

func (s *UploadGatewayLogRequest) SetSecurityToken(v string) *UploadGatewayLogRequest {
	s.SecurityToken = &v
	return s
}

func (s *UploadGatewayLogRequest) Validate() error {
	return dara.Validate(s)
}
