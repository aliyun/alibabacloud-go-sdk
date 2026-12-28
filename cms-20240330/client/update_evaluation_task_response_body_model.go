// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluationTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateEvaluationTaskResponseBody
	GetRequestId() *string
}

type UpdateEvaluationTaskResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 12A345B6-7890-412C-A123-45D678EF9A0B
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateEvaluationTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluationTaskResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateEvaluationTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateEvaluationTaskResponseBody) SetRequestId(v string) *UpdateEvaluationTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateEvaluationTaskResponseBody) Validate() error {
	return dara.Validate(s)
}
