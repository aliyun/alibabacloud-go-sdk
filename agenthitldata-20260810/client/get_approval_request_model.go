// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetApprovalRequest interface {
	dara.Model
	String() string
	GoString() string
	SetApprovalReqId(v string) *GetApprovalRequest
	GetApprovalReqId() *string
}

type GetApprovalRequest struct {
	// The ID of the approval request. The ID can be up to 128 characters in length.
	//
	// This parameter is required.
	//
	// example:
	//
	// APR-cn-hangzhou-00000000-0000-4000-8000-000000000001
	ApprovalReqId *string `json:"ApprovalReqId,omitempty" xml:"ApprovalReqId,omitempty"`
}

func (s GetApprovalRequest) String() string {
	return dara.Prettify(s)
}

func (s GetApprovalRequest) GoString() string {
	return s.String()
}

func (s *GetApprovalRequest) GetApprovalReqId() *string {
	return s.ApprovalReqId
}

func (s *GetApprovalRequest) SetApprovalReqId(v string) *GetApprovalRequest {
	s.ApprovalReqId = &v
	return s
}

func (s *GetApprovalRequest) Validate() error {
	return dara.Validate(s)
}
