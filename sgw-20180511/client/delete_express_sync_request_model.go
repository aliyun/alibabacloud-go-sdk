// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteExpressSyncRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpressSyncId(v string) *DeleteExpressSyncRequest
	GetExpressSyncId() *string
	SetSecurityToken(v string) *DeleteExpressSyncRequest
	GetSecurityToken() *string
}

type DeleteExpressSyncRequest struct {
	// The ID of the express synchronization group.
	//
	// This parameter is required.
	//
	// example:
	//
	// sync-0001xv7je357xn8tr***
	ExpressSyncId *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
}

func (s DeleteExpressSyncRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteExpressSyncRequest) GoString() string {
	return s.String()
}

func (s *DeleteExpressSyncRequest) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *DeleteExpressSyncRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *DeleteExpressSyncRequest) SetExpressSyncId(v string) *DeleteExpressSyncRequest {
	s.ExpressSyncId = &v
	return s
}

func (s *DeleteExpressSyncRequest) SetSecurityToken(v string) *DeleteExpressSyncRequest {
	s.SecurityToken = &v
	return s
}

func (s *DeleteExpressSyncRequest) Validate() error {
	return dara.Validate(s)
}
