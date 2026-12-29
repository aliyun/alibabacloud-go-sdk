// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactProductsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentId(v string) *ListIncidentImpactProductsRequest
	GetIncidentId() *string
}

type ListIncidentImpactProductsRequest struct {
	// 事件单号
	//
	// This parameter is required.
	IncidentId *string `json:"IncidentId,omitempty" xml:"IncidentId,omitempty"`
}

func (s ListIncidentImpactProductsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactProductsRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactProductsRequest) GetIncidentId() *string {
	return s.IncidentId
}

func (s *ListIncidentImpactProductsRequest) SetIncidentId(v string) *ListIncidentImpactProductsRequest {
	s.IncidentId = &v
	return s
}

func (s *ListIncidentImpactProductsRequest) Validate() error {
	return dara.Validate(s)
}
