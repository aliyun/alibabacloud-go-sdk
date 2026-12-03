// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTerminalPolicyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTerminalPolicyId(v string) *DeleteTerminalPolicyRequest
	GetTerminalPolicyId() *string
}

type DeleteTerminalPolicyRequest struct {
	// The ID of the endpoint policy to delete.
	//
	// example:
	//
	// tp-********************
	TerminalPolicyId *string `json:"TerminalPolicyId,omitempty" xml:"TerminalPolicyId,omitempty"`
}

func (s DeleteTerminalPolicyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTerminalPolicyRequest) GoString() string {
	return s.String()
}

func (s *DeleteTerminalPolicyRequest) GetTerminalPolicyId() *string {
	return s.TerminalPolicyId
}

func (s *DeleteTerminalPolicyRequest) SetTerminalPolicyId(v string) *DeleteTerminalPolicyRequest {
	s.TerminalPolicyId = &v
	return s
}

func (s *DeleteTerminalPolicyRequest) Validate() error {
	return dara.Validate(s)
}
