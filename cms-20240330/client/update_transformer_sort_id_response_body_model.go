// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerSortIdResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateTransformerSortIdResponseBody
	GetRequestId() *string
	SetTransformerId(v string) *UpdateTransformerSortIdResponseBody
	GetTransformerId() *string
}

type UpdateTransformerSortIdResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 0CEC5375-C554-562B-A65F-***
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the event processing flow.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
}

func (s UpdateTransformerSortIdResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerSortIdResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTransformerSortIdResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTransformerSortIdResponseBody) GetTransformerId() *string {
	return s.TransformerId
}

func (s *UpdateTransformerSortIdResponseBody) SetRequestId(v string) *UpdateTransformerSortIdResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTransformerSortIdResponseBody) SetTransformerId(v string) *UpdateTransformerSortIdResponseBody {
	s.TransformerId = &v
	return s
}

func (s *UpdateTransformerSortIdResponseBody) Validate() error {
	return dara.Validate(s)
}
