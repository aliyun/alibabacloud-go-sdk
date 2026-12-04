// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantId(v string) *ListTenantUsersRequest
	GetTenantId() *string
}

type ListTenantUsersRequest struct {
	// The MaxCompute tenant ID. If omitted, the tenant of the current caller is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s ListTenantUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTenantUsersRequest) GoString() string {
	return s.String()
}

func (s *ListTenantUsersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *ListTenantUsersRequest) SetTenantId(v string) *ListTenantUsersRequest {
	s.TenantId = &v
	return s
}

func (s *ListTenantUsersRequest) Validate() error {
	return dara.Validate(s)
}
