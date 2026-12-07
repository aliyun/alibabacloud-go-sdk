// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSaseTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CancelSaseTasksResponseBody
	GetRequestId() *string
}

type CancelSaseTasksResponseBody struct {
	// The unique ID of the request.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CancelSaseTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CancelSaseTasksResponseBody) GoString() string {
	return s.String()
}

func (s *CancelSaseTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CancelSaseTasksResponseBody) SetRequestId(v string) *CancelSaseTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *CancelSaseTasksResponseBody) Validate() error {
	return dara.Validate(s)
}
