// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRebootDesktopsInGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *RebootDesktopsInGroupResponseBody
	GetRequestId() *string
}

type RebootDesktopsInGroupResponseBody struct {
	// The unique identifier of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RebootDesktopsInGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RebootDesktopsInGroupResponseBody) GoString() string {
	return s.String()
}

func (s *RebootDesktopsInGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RebootDesktopsInGroupResponseBody) SetRequestId(v string) *RebootDesktopsInGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *RebootDesktopsInGroupResponseBody) Validate() error {
	return dara.Validate(s)
}
