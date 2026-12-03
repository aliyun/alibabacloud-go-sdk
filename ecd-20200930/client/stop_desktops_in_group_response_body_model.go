// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopDesktopsInGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StopDesktopsInGroupResponseBody
	GetRequestId() *string
}

type StopDesktopsInGroupResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StopDesktopsInGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopDesktopsInGroupResponseBody) GoString() string {
	return s.String()
}

func (s *StopDesktopsInGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopDesktopsInGroupResponseBody) SetRequestId(v string) *StopDesktopsInGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopDesktopsInGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
