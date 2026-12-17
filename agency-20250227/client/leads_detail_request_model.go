// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLeadsId(v int64) *LeadsDetailRequest
	GetLeadsId() *int64
}

type LeadsDetailRequest struct {
	// The lead ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12321
	LeadsId *int64 `json:"LeadsId,omitempty" xml:"LeadsId,omitempty"`
}

func (s LeadsDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s LeadsDetailRequest) GoString() string {
	return s.String()
}

func (s *LeadsDetailRequest) GetLeadsId() *int64 {
	return s.LeadsId
}

func (s *LeadsDetailRequest) SetLeadsId(v int64) *LeadsDetailRequest {
	s.LeadsId = &v
	return s
}

func (s *LeadsDetailRequest) Validate() error {
	return dara.Validate(s)
}
