// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTenantRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *CreateTenantRoleResponseBody
	GetData() *string
	SetRequestId(v string) *CreateTenantRoleResponseBody
	GetRequestId() *string
}

type CreateTenantRoleResponseBody struct {
	// Returns success if the operation is successful.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The unique ID of the API request. You can provide this ID to troubleshoot API call issues.
	//
	// example:
	//
	// 0be3e0aa16667684362147582e038f
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateTenantRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateTenantRoleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTenantRoleResponseBody) GetData() *string {
	return s.Data
}

func (s *CreateTenantRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateTenantRoleResponseBody) SetData(v string) *CreateTenantRoleResponseBody {
	s.Data = &v
	return s
}

func (s *CreateTenantRoleResponseBody) SetRequestId(v string) *CreateTenantRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateTenantRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
