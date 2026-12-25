// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerGatewayRemoteSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGatewayId(v string) *TriggerGatewayRemoteSyncRequest
	GetGatewayId() *string
	SetIndexId(v string) *TriggerGatewayRemoteSyncRequest
	GetIndexId() *string
	SetPath(v string) *TriggerGatewayRemoteSyncRequest
	GetPath() *string
	SetSecurityToken(v string) *TriggerGatewayRemoteSyncRequest
	GetSecurityToken() *string
}

type TriggerGatewayRemoteSyncRequest struct {
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-0004wacp5e4ll1542****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The ID of the share.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFSshare_12012112****
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// The path on which you want to trigger reverse synchronization.
	//
	// example:
	//
	// /dirchild24120121****
	Path          *string `json:"Path,omitempty" xml:"Path,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s TriggerGatewayRemoteSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s TriggerGatewayRemoteSyncRequest) GoString() string {
	return s.String()
}

func (s *TriggerGatewayRemoteSyncRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *TriggerGatewayRemoteSyncRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *TriggerGatewayRemoteSyncRequest) GetPath() *string {
	return s.Path
}

func (s *TriggerGatewayRemoteSyncRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *TriggerGatewayRemoteSyncRequest) SetGatewayId(v string) *TriggerGatewayRemoteSyncRequest {
	s.GatewayId = &v
	return s
}

func (s *TriggerGatewayRemoteSyncRequest) SetIndexId(v string) *TriggerGatewayRemoteSyncRequest {
	s.IndexId = &v
	return s
}

func (s *TriggerGatewayRemoteSyncRequest) SetPath(v string) *TriggerGatewayRemoteSyncRequest {
	s.Path = &v
	return s
}

func (s *TriggerGatewayRemoteSyncRequest) SetSecurityToken(v string) *TriggerGatewayRemoteSyncRequest {
	s.SecurityToken = &v
	return s
}

func (s *TriggerGatewayRemoteSyncRequest) Validate() error {
	return dara.Validate(s)
}
