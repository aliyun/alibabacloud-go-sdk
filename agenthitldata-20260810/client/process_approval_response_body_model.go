// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iProcessApprovalResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ProcessApprovalResponseBody
	GetRequestId() *string
	SetStatus(v string) *ProcessApprovalResponseBody
	GetStatus() *string
}

type ProcessApprovalResponseBody struct {
	// The ID of the API request, which is used to correlate requests and troubleshoot issues.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000002
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The approval status after the action is performed. Valid values:
	//
	// - APPROVED: The request is approved.
	//
	// - REJECTED: The request is rejected.
	//
	// - RECALLED: The request is recalled.
	//
	// example:
	//
	// APPROVED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s ProcessApprovalResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ProcessApprovalResponseBody) GoString() string {
	return s.String()
}

func (s *ProcessApprovalResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ProcessApprovalResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ProcessApprovalResponseBody) SetRequestId(v string) *ProcessApprovalResponseBody {
	s.RequestId = &v
	return s
}

func (s *ProcessApprovalResponseBody) SetStatus(v string) *ProcessApprovalResponseBody {
	s.Status = &v
	return s
}

func (s *ProcessApprovalResponseBody) Validate() error {
	return dara.Validate(s)
}
