// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStartDesktopsInGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StartDesktopsInGroupResponseBody
	GetRequestId() *string
}

type StartDesktopsInGroupResponseBody struct {
	// The unique identifier of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StartDesktopsInGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StartDesktopsInGroupResponseBody) GoString() string {
	return s.String()
}

func (s *StartDesktopsInGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StartDesktopsInGroupResponseBody) SetRequestId(v string) *StartDesktopsInGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *StartDesktopsInGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
