// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDisposableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEmail(v string) *CheckDisposableRequest
	GetEmail() *string
	SetTimeout(v int64) *CheckDisposableRequest
	GetTimeout() *int64
}

type CheckDisposableRequest struct {
	// example:
	//
	// Txxxxm@xxxx.com
	Email *string `json:"Email,omitempty" xml:"Email,omitempty"`
	// example:
	//
	// 5
	Timeout *int64 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
}

func (s CheckDisposableRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckDisposableRequest) GoString() string {
	return s.String()
}

func (s *CheckDisposableRequest) GetEmail() *string {
	return s.Email
}

func (s *CheckDisposableRequest) GetTimeout() *int64 {
	return s.Timeout
}

func (s *CheckDisposableRequest) SetEmail(v string) *CheckDisposableRequest {
	s.Email = &v
	return s
}

func (s *CheckDisposableRequest) SetTimeout(v int64) *CheckDisposableRequest {
	s.Timeout = &v
	return s
}

func (s *CheckDisposableRequest) Validate() error {
	return dara.Validate(s)
}
