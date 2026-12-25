// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddSharesToExpressSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpressSyncId(v string) *AddSharesToExpressSyncRequest
	GetExpressSyncId() *string
	SetGatewayShares(v string) *AddSharesToExpressSyncRequest
	GetGatewayShares() *string
	SetSecurityToken(v string) *AddSharesToExpressSyncRequest
	GetSecurityToken() *string
}

type AddSharesToExpressSyncRequest struct {
	// The ID of the express synchronization group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sync-0001xv7je357xn8tr***
	ExpressSyncId *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	// The names of the gateway shares. You can add multiple shares. The value is in JSON format. Example: {"GatewayId1":"Share1,Share2","GatewayId2":"Share1,Share2"}.
	//
	// This parameter is required.
	//
	// example:
	//
	// {"gw-000gwgp0j3jp8cb3t***":"share1,share2","gw-0001b2otnkdzte62j***":"weekly"}
	GatewayShares *string `json:"GatewayShares,omitempty" xml:"GatewayShares,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s AddSharesToExpressSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s AddSharesToExpressSyncRequest) GoString() string {
	return s.String()
}

func (s *AddSharesToExpressSyncRequest) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *AddSharesToExpressSyncRequest) GetGatewayShares() *string {
	return s.GatewayShares
}

func (s *AddSharesToExpressSyncRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *AddSharesToExpressSyncRequest) SetExpressSyncId(v string) *AddSharesToExpressSyncRequest {
	s.ExpressSyncId = &v
	return s
}

func (s *AddSharesToExpressSyncRequest) SetGatewayShares(v string) *AddSharesToExpressSyncRequest {
	s.GatewayShares = &v
	return s
}

func (s *AddSharesToExpressSyncRequest) SetSecurityToken(v string) *AddSharesToExpressSyncRequest {
	s.SecurityToken = &v
	return s
}

func (s *AddSharesToExpressSyncRequest) Validate() error {
	return dara.Validate(s)
}
