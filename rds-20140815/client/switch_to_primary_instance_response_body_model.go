// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchToPrimaryInstanceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SwitchToPrimaryInstanceResponseBody
	GetRequestId() *string
}

type SwitchToPrimaryInstanceResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 7A41C147-C8D0-4DAE-A1A2-17EBCD60DFA1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SwitchToPrimaryInstanceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SwitchToPrimaryInstanceResponseBody) GoString() string {
	return s.String()
}

func (s *SwitchToPrimaryInstanceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SwitchToPrimaryInstanceResponseBody) SetRequestId(v string) *SwitchToPrimaryInstanceResponseBody {
	s.RequestId = &v
	return s
}

func (s *SwitchToPrimaryInstanceResponseBody) Validate() error {
	return dara.Validate(s)
}
