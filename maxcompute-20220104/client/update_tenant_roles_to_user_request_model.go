// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTenantRolesToUserRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *UpdateTenantRolesToUserRequest
	GetBody() *string
	SetRegion(v string) *UpdateTenantRolesToUserRequest
	GetRegion() *string
	SetTenantId(v string) *UpdateTenantRolesToUserRequest
	GetTenantId() *string
}

type UpdateTenantRolesToUserRequest struct {
	// The JSON request body. The accountName and accountId parameters are used to identify the user. The grant parameter specifies the list of role names to grant, and the revoke parameter specifies the list of role names to revoke.
	//
	// example:
	//
	// {"accountName":"RAM$example-owner@example.com:analyst","accountId":"1234567890123457","grant":["example_reader"]}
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

func (s UpdateTenantRolesToUserRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTenantRolesToUserRequest) GoString() string {
	return s.String()
}

func (s *UpdateTenantRolesToUserRequest) GetBody() *string {
	return s.Body
}

func (s *UpdateTenantRolesToUserRequest) GetRegion() *string {
	return s.Region
}

func (s *UpdateTenantRolesToUserRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *UpdateTenantRolesToUserRequest) SetBody(v string) *UpdateTenantRolesToUserRequest {
	s.Body = &v
	return s
}

func (s *UpdateTenantRolesToUserRequest) SetRegion(v string) *UpdateTenantRolesToUserRequest {
	s.Region = &v
	return s
}

func (s *UpdateTenantRolesToUserRequest) SetTenantId(v string) *UpdateTenantRolesToUserRequest {
	s.TenantId = &v
	return s
}

func (s *UpdateTenantRolesToUserRequest) Validate() error {
	return dara.Validate(s)
}
