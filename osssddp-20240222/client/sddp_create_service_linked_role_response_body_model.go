// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCreateServiceLinkedRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetHasPermission(v bool) *SddpCreateServiceLinkedRoleResponseBody
	GetHasPermission() *bool
	SetRequestId(v string) *SddpCreateServiceLinkedRoleResponseBody
	GetRequestId() *string
}

type SddpCreateServiceLinkedRoleResponseBody struct {
	// Indicates whether the service-linked role is successfully activated. A value of true indicates that the role is activated. A value of false indicates that the role is not activated.
	HasPermission *bool `json:"HasPermission,omitempty" xml:"HasPermission,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpCreateServiceLinkedRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpCreateServiceLinkedRoleResponseBody) GoString() string {
	return s.String()
}

func (s *SddpCreateServiceLinkedRoleResponseBody) GetHasPermission() *bool {
	return s.HasPermission
}

func (s *SddpCreateServiceLinkedRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpCreateServiceLinkedRoleResponseBody) SetHasPermission(v bool) *SddpCreateServiceLinkedRoleResponseBody {
	s.HasPermission = &v
	return s
}

func (s *SddpCreateServiceLinkedRoleResponseBody) SetRequestId(v string) *SddpCreateServiceLinkedRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpCreateServiceLinkedRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
