// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTlsInspectRuleRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTlsInspectRuleId(v string) *DeleteTlsInspectRuleRequest
	GetTlsInspectRuleId() *string
}

type DeleteTlsInspectRuleRequest struct {
	// The ID of the TLS inspection policy.
	//
	// This parameter is required.
	//
	// example:
	//
	// tir-ed0db721f*****ab262
	TlsInspectRuleId *string `json:"TlsInspectRuleId,omitempty" xml:"TlsInspectRuleId,omitempty"`
}

func (s DeleteTlsInspectRuleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTlsInspectRuleRequest) GoString() string {
	return s.String()
}

func (s *DeleteTlsInspectRuleRequest) GetTlsInspectRuleId() *string {
	return s.TlsInspectRuleId
}

func (s *DeleteTlsInspectRuleRequest) SetTlsInspectRuleId(v string) *DeleteTlsInspectRuleRequest {
	s.TlsInspectRuleId = &v
	return s
}

func (s *DeleteTlsInspectRuleRequest) Validate() error {
	return dara.Validate(s)
}
