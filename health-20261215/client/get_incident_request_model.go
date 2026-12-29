// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentId(v string) *GetIncidentRequest
	GetIncidentId() *string
}

type GetIncidentRequest struct {
	// 事件单号
	//
	// This parameter is required.
	IncidentId *string `json:"IncidentId,omitempty" xml:"IncidentId,omitempty"`
}

func (s GetIncidentRequest) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentRequest) GoString() string {
	return s.String()
}

func (s *GetIncidentRequest) GetIncidentId() *string {
	return s.IncidentId
}

func (s *GetIncidentRequest) SetIncidentId(v string) *GetIncidentRequest {
	s.IncidentId = &v
	return s
}

func (s *GetIncidentRequest) Validate() error {
	return dara.Validate(s)
}
