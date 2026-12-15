// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTlsInspectRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdateTlsInspectRuleResponseBody
	GetRequestId() *string
}

type UpdateTlsInspectRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// B5EE02F9****AA49****F9F8D69483C1
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateTlsInspectRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTlsInspectRuleResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTlsInspectRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTlsInspectRuleResponseBody) SetRequestId(v string) *UpdateTlsInspectRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTlsInspectRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
