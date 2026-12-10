// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *IncidentForView) *GetIncidentResponseBody
	GetData() *IncidentForView
	SetRequestId(v string) *GetIncidentResponseBody
	GetRequestId() *string
}

type GetIncidentResponseBody struct {
	// The incident details object.
	//
	// example:
	//
	// 3
	Data *IncidentForView `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetIncidentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentResponseBody) GoString() string {
	return s.String()
}

func (s *GetIncidentResponseBody) GetData() *IncidentForView {
	return s.Data
}

func (s *GetIncidentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIncidentResponseBody) SetData(v *IncidentForView) *GetIncidentResponseBody {
	s.Data = v
	return s
}

func (s *GetIncidentResponseBody) SetRequestId(v string) *GetIncidentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIncidentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
