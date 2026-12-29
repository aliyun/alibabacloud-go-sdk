// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentId(v string) *ListIncidentImpactRegionsRequest
	GetIncidentId() *string
}

type ListIncidentImpactRegionsRequest struct {
	// 事件单号
	//
	// This parameter is required.
	IncidentId *string `json:"IncidentId,omitempty" xml:"IncidentId,omitempty"`
}

func (s ListIncidentImpactRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactRegionsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactRegionsRequest) GetIncidentId() *string {
	return s.IncidentId
}

func (s *ListIncidentImpactRegionsRequest) SetIncidentId(v string) *ListIncidentImpactRegionsRequest {
	s.IncidentId = &v
	return s
}

func (s *ListIncidentImpactRegionsRequest) Validate() error {
	return dara.Validate(s)
}
