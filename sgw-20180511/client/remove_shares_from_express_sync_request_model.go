// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveSharesFromExpressSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpressSyncId(v string) *RemoveSharesFromExpressSyncRequest
	GetExpressSyncId() *string
	SetGatewayShares(v string) *RemoveSharesFromExpressSyncRequest
	GetGatewayShares() *string
	SetSecurityToken(v string) *RemoveSharesFromExpressSyncRequest
	GetSecurityToken() *string
}

type RemoveSharesFromExpressSyncRequest struct {
	// The ID of the express synchronization group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sync-0001xv7je357xn8tr***
	ExpressSyncId *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	// The names of the gateway shares. You can delete multiple shares. The JSON format is:
	//
	// - {"Gateway ID 1":"Share 1,Share 2","Gateway ID 2":"Share 1,Share 2"}
	//
	// This parameter is required.
	//
	// example:
	//
	// {"gw-000gwgp0j3jp8cb3t***":"share1,share2","gw-0001b2otnkdzte62j***":"weekly"}
	GatewayShares *string `json:"GatewayShares,omitempty" xml:"GatewayShares,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s RemoveSharesFromExpressSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveSharesFromExpressSyncRequest) GoString() string {
	return s.String()
}

func (s *RemoveSharesFromExpressSyncRequest) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *RemoveSharesFromExpressSyncRequest) GetGatewayShares() *string {
	return s.GatewayShares
}

func (s *RemoveSharesFromExpressSyncRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *RemoveSharesFromExpressSyncRequest) SetExpressSyncId(v string) *RemoveSharesFromExpressSyncRequest {
	s.ExpressSyncId = &v
	return s
}

func (s *RemoveSharesFromExpressSyncRequest) SetGatewayShares(v string) *RemoveSharesFromExpressSyncRequest {
	s.GatewayShares = &v
	return s
}

func (s *RemoveSharesFromExpressSyncRequest) SetSecurityToken(v string) *RemoveSharesFromExpressSyncRequest {
	s.SecurityToken = &v
	return s
}

func (s *RemoveSharesFromExpressSyncRequest) Validate() error {
	return dara.Validate(s)
}
