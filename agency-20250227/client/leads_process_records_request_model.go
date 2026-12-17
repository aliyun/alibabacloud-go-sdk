// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsProcessRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLeadsId(v int64) *LeadsProcessRecordsRequest
	GetLeadsId() *int64
}

type LeadsProcessRecordsRequest struct {
	// The ID of the lead. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12321
	LeadsId *int64 `json:"LeadsId,omitempty" xml:"LeadsId,omitempty"`
}

func (s LeadsProcessRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s LeadsProcessRecordsRequest) GoString() string {
	return s.String()
}

func (s *LeadsProcessRecordsRequest) GetLeadsId() *int64 {
	return s.LeadsId
}

func (s *LeadsProcessRecordsRequest) SetLeadsId(v int64) *LeadsProcessRecordsRequest {
	s.LeadsId = &v
	return s
}

func (s *LeadsProcessRecordsRequest) Validate() error {
	return dara.Validate(s)
}
