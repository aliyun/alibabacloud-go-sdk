// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveIncidentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *IncidentForView) *ResolveIncidentResponseBody
	GetData() *IncidentForView
	SetRequestId(v string) *ResolveIncidentResponseBody
	GetRequestId() *string
}

type ResolveIncidentResponseBody struct {
	// The single alert template object.
	//
	// example:
	//
	// 6
	Data *IncidentForView `json:"data,omitempty" xml:"data,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 264C3E89-XXXX-XXXX-XXXX-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ResolveIncidentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ResolveIncidentResponseBody) GoString() string {
	return s.String()
}

func (s *ResolveIncidentResponseBody) GetData() *IncidentForView {
	return s.Data
}

func (s *ResolveIncidentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ResolveIncidentResponseBody) SetData(v *IncidentForView) *ResolveIncidentResponseBody {
	s.Data = v
	return s
}

func (s *ResolveIncidentResponseBody) SetRequestId(v string) *ResolveIncidentResponseBody {
	s.RequestId = &v
	return s
}

func (s *ResolveIncidentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}
