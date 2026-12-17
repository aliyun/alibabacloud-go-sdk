// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerInvitationListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRecordId(v int64) *GetCustomerInvitationListRequest
	GetRecordId() *int64
}

type GetCustomerInvitationListRequest struct {
	// The ID of the registration record. The value must be a positive integer.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10001
	RecordId *int64 `json:"RecordId,omitempty" xml:"RecordId,omitempty"`
}

func (s GetCustomerInvitationListRequest) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerInvitationListRequest) GoString() string {
	return s.String()
}

func (s *GetCustomerInvitationListRequest) GetRecordId() *int64 {
	return s.RecordId
}

func (s *GetCustomerInvitationListRequest) SetRecordId(v int64) *GetCustomerInvitationListRequest {
	s.RecordId = &v
	return s
}

func (s *GetCustomerInvitationListRequest) Validate() error {
	return dara.Validate(s)
}
