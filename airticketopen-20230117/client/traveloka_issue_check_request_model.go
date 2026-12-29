// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTravelokaIssueCheckRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUniqueId(v string) *TravelokaIssueCheckRequest
	GetUniqueId() *string
}

type TravelokaIssueCheckRequest struct {
	// example:
	//
	// U1
	UniqueId *string `json:"uniqueId,omitempty" xml:"uniqueId,omitempty"`
}

func (s TravelokaIssueCheckRequest) String() string {
	return dara.Prettify(s)
}

func (s TravelokaIssueCheckRequest) GoString() string {
	return s.String()
}

func (s *TravelokaIssueCheckRequest) GetUniqueId() *string {
	return s.UniqueId
}

func (s *TravelokaIssueCheckRequest) SetUniqueId(v string) *TravelokaIssueCheckRequest {
	s.UniqueId = &v
	return s
}

func (s *TravelokaIssueCheckRequest) Validate() error {
	return dara.Validate(s)
}
