// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopPostUserAuditLogResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *StopPostUserAuditLogResponseBody
	GetRequestId() *string
}

type StopPostUserAuditLogResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s StopPostUserAuditLogResponseBody) String() string {
	return dara.Prettify(s)
}

func (s StopPostUserAuditLogResponseBody) GoString() string {
	return s.String()
}

func (s *StopPostUserAuditLogResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *StopPostUserAuditLogResponseBody) SetRequestId(v string) *StopPostUserAuditLogResponseBody {
	s.RequestId = &v
	return s
}

func (s *StopPostUserAuditLogResponseBody) Validate() error {
	return dara.Validate(s)
}
