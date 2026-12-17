// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *IntelligenceDetailRequest
	GetGroupId() *int64
}

type IntelligenceDetailRequest struct {
	// The ID of the intelligence group.
	//
	// This parameter is required.
	//
	// example:
	//
	// 18912
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
}

func (s IntelligenceDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceDetailRequest) GoString() string {
	return s.String()
}

func (s *IntelligenceDetailRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *IntelligenceDetailRequest) SetGroupId(v int64) *IntelligenceDetailRequest {
	s.GroupId = &v
	return s
}

func (s *IntelligenceDetailRequest) Validate() error {
	return dara.Validate(s)
}
