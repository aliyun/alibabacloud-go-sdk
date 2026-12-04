// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *RemoveTenantUsersRequest
	GetBody() *string
	SetRegion(v string) *RemoveTenantUsersRequest
	GetRegion() *string
	SetTenantId(v string) *RemoveTenantUsersRequest
	GetTenantId() *string
}

type RemoveTenantUsersRequest struct {
	// The JSON request body. The users field is a list of account ID strings for the users to remove. You can obtain the account IDs by calling ListTenantUsers.
	//
	// example:
	//
	// {"users":["1234567890123457"]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant to which the current caller belongs is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s RemoveTenantUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantUsersRequest) GoString() string {
	return s.String()
}

func (s *RemoveTenantUsersRequest) GetBody() *string {
	return s.Body
}

func (s *RemoveTenantUsersRequest) GetRegion() *string {
	return s.Region
}

func (s *RemoveTenantUsersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *RemoveTenantUsersRequest) SetBody(v string) *RemoveTenantUsersRequest {
	s.Body = &v
	return s
}

func (s *RemoveTenantUsersRequest) SetRegion(v string) *RemoveTenantUsersRequest {
	s.Region = &v
	return s
}

func (s *RemoveTenantUsersRequest) SetTenantId(v string) *RemoveTenantUsersRequest {
	s.TenantId = &v
	return s
}

func (s *RemoveTenantUsersRequest) Validate() error {
	return dara.Validate(s)
}
