// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataConnectorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteDataConnectorResponseBody
	GetRequestId() *string
}

type DeleteDataConnectorResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 9AAA9ED9-78F4-5021-86DC-D51C7511****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteDataConnectorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataConnectorResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteDataConnectorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteDataConnectorResponseBody) SetRequestId(v string) *DeleteDataConnectorResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteDataConnectorResponseBody) Validate() error {
	return dara.Validate(s)
}
