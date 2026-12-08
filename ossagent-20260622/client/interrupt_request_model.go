// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iInterruptRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEnv(v string) *InterruptRequest
	GetEnv() *string
}

type InterruptRequest struct {
	// The name of the dedicated environment for the agent.
	//
	// example:
	//
	// poc
	Env *string `json:"env,omitempty" xml:"env,omitempty"`
}

func (s InterruptRequest) String() string {
	return dara.Prettify(s)
}

func (s InterruptRequest) GoString() string {
	return s.String()
}

func (s *InterruptRequest) GetEnv() *string {
	return s.Env
}

func (s *InterruptRequest) SetEnv(v string) *InterruptRequest {
	s.Env = &v
	return s
}

func (s *InterruptRequest) Validate() error {
	return dara.Validate(s)
}
