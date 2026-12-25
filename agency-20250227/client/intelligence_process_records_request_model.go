// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iIntelligenceProcessRecordsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupId(v int64) *IntelligenceProcessRecordsRequest
	GetGroupId() *int64
}

type IntelligenceProcessRecordsRequest struct {
	// The intelligence group ID.
	//
	// example:
	//
	// 12331
	GroupId *int64 `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
}

func (s IntelligenceProcessRecordsRequest) String() string {
	return dara.Prettify(s)
}

func (s IntelligenceProcessRecordsRequest) GoString() string {
	return s.String()
}

func (s *IntelligenceProcessRecordsRequest) GetGroupId() *int64 {
	return s.GroupId
}

func (s *IntelligenceProcessRecordsRequest) SetGroupId(v int64) *IntelligenceProcessRecordsRequest {
	s.GroupId = &v
	return s
}

func (s *IntelligenceProcessRecordsRequest) Validate() error {
	return dara.Validate(s)
}
