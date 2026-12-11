// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetVisitId(v int64) *VisitDetailRequest
	GetVisitId() *int64
}

type VisitDetailRequest struct {
	// The visit ID.
	//
	// example:
	//
	// 1234
	VisitId *int64 `json:"VisitId,omitempty" xml:"VisitId,omitempty"`
}

func (s VisitDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s VisitDetailRequest) GoString() string {
	return s.String()
}

func (s *VisitDetailRequest) GetVisitId() *int64 {
	return s.VisitId
}

func (s *VisitDetailRequest) SetVisitId(v int64) *VisitDetailRequest {
	s.VisitId = &v
	return s
}

func (s *VisitDetailRequest) Validate() error {
	return dara.Validate(s)
}
