// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluatorVersionStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateEvaluatorVersionStatusResponseBody
	GetRequestId() *string
}

type UpdateEvaluatorVersionStatusResponseBody struct {
	// The unique identifier of the request.
	//
	// example:
	//
	// 3FE4CD1E-FF41-56BE-B590-7A021D9C1524
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateEvaluatorVersionStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorVersionStatusResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorVersionStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateEvaluatorVersionStatusResponseBody) SetRequestId(v string) *UpdateEvaluatorVersionStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
