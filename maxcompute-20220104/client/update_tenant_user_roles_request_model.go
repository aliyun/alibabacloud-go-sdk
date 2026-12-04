// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantUserRolesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccountId(v string) *UpdateTenantUserRolesRequest
	GetAccountId() *string
	SetGrant(v []*string) *UpdateTenantUserRolesRequest
	GetGrant() []*string
	SetRevoke(v []*string) *UpdateTenantUserRolesRequest
	GetRevoke() []*string
}

type UpdateTenantUserRolesRequest struct {
	// The user account ID in the MaxCompute tenant.
	//
	// example:
	//
	// 100931896542****
	AccountId *string `json:"accountId,omitempty" xml:"accountId,omitempty"`
	// The list of tenant role names to be granted to the user.
	Grant []*string `json:"grant,omitempty" xml:"grant,omitempty" type:"Repeated"`
	// The list of tenant role names to be revoked from the user.
	Revoke []*string `json:"revoke,omitempty" xml:"revoke,omitempty" type:"Repeated"`
}

func (s UpdateTenantUserRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantUserRolesRequest) GoString() string {
	return s.String()
}

func (s *UpdateTenantUserRolesRequest) GetAccountId() *string {
	return s.AccountId
}

func (s *UpdateTenantUserRolesRequest) GetGrant() []*string {
	return s.Grant
}

func (s *UpdateTenantUserRolesRequest) GetRevoke() []*string {
	return s.Revoke
}

func (s *UpdateTenantUserRolesRequest) SetAccountId(v string) *UpdateTenantUserRolesRequest {
	s.AccountId = &v
	return s
}

func (s *UpdateTenantUserRolesRequest) SetGrant(v []*string) *UpdateTenantUserRolesRequest {
	s.Grant = v
	return s
}

func (s *UpdateTenantUserRolesRequest) SetRevoke(v []*string) *UpdateTenantUserRolesRequest {
	s.Revoke = v
	return s
}

func (s *UpdateTenantUserRolesRequest) Validate() error {
	return dara.Validate(s)
}
