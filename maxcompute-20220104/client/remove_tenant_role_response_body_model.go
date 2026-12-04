// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveTenantRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *RemoveTenantRoleResponseBody
	GetData() *string
	SetRequestId(v string) *RemoveTenantRoleResponseBody
	GetRequestId() *string
}

type RemoveTenantRoleResponseBody struct {
	// Returns success if the operation succeeds.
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

func (s RemoveTenantRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RemoveTenantRoleResponseBody) GoString() string {
	return s.String()
}

func (s *RemoveTenantRoleResponseBody) GetData() *string {
	return s.Data
}

func (s *RemoveTenantRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RemoveTenantRoleResponseBody) SetData(v string) *RemoveTenantRoleResponseBody {
	s.Data = &v
	return s
}

func (s *RemoveTenantRoleResponseBody) SetRequestId(v string) *RemoveTenantRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *RemoveTenantRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
