// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTransformerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteTransformerResponseBody
	GetRequestId() *string
	SetTransformerId(v string) *DeleteTransformerResponseBody
	GetTransformerId() *string
}

type DeleteTransformerResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The ID of the deleted event processing flow.
	//
	// example:
	//
	// 1123123123123
	TransformerId *string `json:"transformerId,omitempty" xml:"transformerId,omitempty"`
}

func (s DeleteTransformerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteTransformerResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteTransformerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteTransformerResponseBody) GetTransformerId() *string {
	return s.TransformerId
}

func (s *DeleteTransformerResponseBody) SetRequestId(v string) *DeleteTransformerResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteTransformerResponseBody) SetTransformerId(v string) *DeleteTransformerResponseBody {
	s.TransformerId = &v
	return s
}

func (s *DeleteTransformerResponseBody) Validate() error {
	return dara.Validate(s)
}
