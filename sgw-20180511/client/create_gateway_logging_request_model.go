// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayLoggingRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *CreateGatewayLoggingRequest
	GetGatewayId() *string
	SetSecurityToken(v string) *CreateGatewayLoggingRequest
	GetSecurityToken() *string
	SetSlsLogstore(v string) *CreateGatewayLoggingRequest
	GetSlsLogstore() *string
	SetSlsProject(v string) *CreateGatewayLoggingRequest
	GetSlsProject() *string
}

type CreateGatewayLoggingRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfw****
	GatewayId     *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The Simple Log Service (SLS) Logstore.
	//
	// This parameter is required.
	//
	// example:
	//
	// logs****
	SlsLogstore *string `json:"SlsLogstore,omitempty" xml:"SlsLogstore,omitempty"`
	// The Simple Log Service (SLS) project.
	//
	// This parameter is required.
	//
	// example:
	//
	// alex****
	SlsProject *string `json:"SlsProject,omitempty" xml:"SlsProject,omitempty"`
}

func (s CreateGatewayLoggingRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayLoggingRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayLoggingRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayLoggingRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewayLoggingRequest) GetSlsLogstore() *string {
	return s.SlsLogstore
}

func (s *CreateGatewayLoggingRequest) GetSlsProject() *string {
	return s.SlsProject
}

func (s *CreateGatewayLoggingRequest) SetGatewayId(v string) *CreateGatewayLoggingRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayLoggingRequest) SetSecurityToken(v string) *CreateGatewayLoggingRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewayLoggingRequest) SetSlsLogstore(v string) *CreateGatewayLoggingRequest {
	s.SlsLogstore = &v
	return s
}

func (s *CreateGatewayLoggingRequest) SetSlsProject(v string) *CreateGatewayLoggingRequest {
	s.SlsProject = &v
	return s
}

func (s *CreateGatewayLoggingRequest) Validate() error {
	return dara.Validate(s)
}
