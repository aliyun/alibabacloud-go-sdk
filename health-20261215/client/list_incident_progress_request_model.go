// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentProgressRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentId(v string) *ListIncidentProgressRequest
	GetIncidentId() *string
}

type ListIncidentProgressRequest struct {
	// 事件单号
	//
	// This parameter is required.
	IncidentId *string `json:"IncidentId,omitempty" xml:"IncidentId,omitempty"`
}

func (s ListIncidentProgressRequest) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentProgressRequest) GoString() string {
	return s.String()
}

func (s *ListIncidentProgressRequest) GetIncidentId() *string {
	return s.IncidentId
}

func (s *ListIncidentProgressRequest) SetIncidentId(v string) *ListIncidentProgressRequest {
	s.IncidentId = &v
	return s
}

func (s *ListIncidentProgressRequest) Validate() error {
	return dara.Validate(s)
}
