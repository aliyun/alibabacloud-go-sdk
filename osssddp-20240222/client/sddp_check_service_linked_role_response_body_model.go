// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCheckServiceLinkedRoleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetExists(v bool) *SddpCheckServiceLinkedRoleResponseBody
	GetExists() *bool
	SetRequestId(v string) *SddpCheckServiceLinkedRoleResponseBody
	GetRequestId() *string
}

type SddpCheckServiceLinkedRoleResponseBody struct {
	// Indicates whether the service-linked role exists. Valid values:
	//
	// - true: The role exists.
	//
	// - false: The role does not exist.
	Exists *bool `json:"Exists,omitempty" xml:"Exists,omitempty"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SddpCheckServiceLinkedRoleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpCheckServiceLinkedRoleResponseBody) GoString() string {
	return s.String()
}

func (s *SddpCheckServiceLinkedRoleResponseBody) GetExists() *bool {
	return s.Exists
}

func (s *SddpCheckServiceLinkedRoleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpCheckServiceLinkedRoleResponseBody) SetExists(v bool) *SddpCheckServiceLinkedRoleResponseBody {
	s.Exists = &v
	return s
}

func (s *SddpCheckServiceLinkedRoleResponseBody) SetRequestId(v string) *SddpCheckServiceLinkedRoleResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpCheckServiceLinkedRoleResponseBody) Validate() error {
	return dara.Validate(s)
}
