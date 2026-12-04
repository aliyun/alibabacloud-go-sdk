// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddTenantUsersRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *AddTenantUsersRequest
	GetBody() *string
	SetRegion(v string) *AddTenantUsersRequest
	GetRegion() *string
	SetTenantId(v string) *AddTenantUsersRequest
	GetTenantId() *string
}

type AddTenantUsersRequest struct {
	// The JSON request body. The users field is a non-empty list of users. Each item must include an accountName. If the account name is prefixed with ALIYUN$ or RAM$, the user is added by account name. For other accounts, an accountId must also be provided. The roles field is an optional list of tenant role names.
	//
	// example:
	//
	// {"users":[{"accountName":"RAM$example-owner@example.com:analyst","roles":["example_reader"]}]}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The MaxCompute tenant ID. If omitted, the tenant of the current caller is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s AddTenantUsersRequest) String() string {
	return dara.Prettify(s)
}

func (s AddTenantUsersRequest) GoString() string {
	return s.String()
}

func (s *AddTenantUsersRequest) GetBody() *string {
	return s.Body
}

func (s *AddTenantUsersRequest) GetRegion() *string {
	return s.Region
}

func (s *AddTenantUsersRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *AddTenantUsersRequest) SetBody(v string) *AddTenantUsersRequest {
	s.Body = &v
	return s
}

func (s *AddTenantUsersRequest) SetRegion(v string) *AddTenantUsersRequest {
	s.Region = &v
	return s
}

func (s *AddTenantUsersRequest) SetTenantId(v string) *AddTenantUsersRequest {
	s.TenantId = &v
	return s
}

func (s *AddTenantUsersRequest) Validate() error {
	return dara.Validate(s)
}
