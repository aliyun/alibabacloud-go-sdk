// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTenantUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountId(v string) *GetTenantUserRequest
	GetAccountId() *string
}

type GetTenantUserRequest struct {
	// The ID of the user account in the MaxCompute tenant.
	//
	// This parameter is required.
	//
	// example:
	//
	// 100931896542****
	AccountId *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
}

func (s GetTenantUserRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTenantUserRequest) GoString() string {
	return s.String()
}

func (s *GetTenantUserRequest) GetAccountId() *string {
	return s.AccountId
}

func (s *GetTenantUserRequest) SetAccountId(v string) *GetTenantUserRequest {
	s.AccountId = &v
	return s
}

func (s *GetTenantUserRequest) Validate() error {
	return dara.Validate(s)
}
