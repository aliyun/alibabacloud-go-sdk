// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FindCodeRequest
	GetCode() *string
}

type FindCodeRequest struct {
	// This parameter is required.
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
}

func (s FindCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s FindCodeRequest) GoString() string {
	return s.String()
}

func (s *FindCodeRequest) GetCode() *string {
	return s.Code
}

func (s *FindCodeRequest) SetCode(v string) *FindCodeRequest {
	s.Code = &v
	return s
}

func (s *FindCodeRequest) Validate() error {
	return dara.Validate(s)
}
