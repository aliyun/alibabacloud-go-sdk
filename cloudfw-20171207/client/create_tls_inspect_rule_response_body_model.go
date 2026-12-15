// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateTlsInspectRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateTlsInspectRuleResponseBody
	GetRequestId() *string
	SetTlsInspectRuleId(v string) *CreateTlsInspectRuleResponseBody
	GetTlsInspectRuleId() *string
}

type CreateTlsInspectRuleResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// 0DC783F1-B3A7-578D-8A63-*****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the TLS inspection policy.
	//
	// example:
	//
	// tir-ed0db721f9*****ab262
	TlsInspectRuleId *string `json:"TlsInspectRuleId,omitempty" xml:"TlsInspectRuleId,omitempty"`
}

func (s CreateTlsInspectRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateTlsInspectRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateTlsInspectRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateTlsInspectRuleResponseBody) GetTlsInspectRuleId() *string {
	return s.TlsInspectRuleId
}

func (s *CreateTlsInspectRuleResponseBody) SetRequestId(v string) *CreateTlsInspectRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateTlsInspectRuleResponseBody) SetTlsInspectRuleId(v string) *CreateTlsInspectRuleResponseBody {
	s.TlsInspectRuleId = &v
	return s
}

func (s *CreateTlsInspectRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
