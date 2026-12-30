// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCodeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliuid(v int64) *CheckCodeRequest
	GetAliuid() *int64
	SetCode(v string) *CheckCodeRequest
	GetCode() *string
}

type CheckCodeRequest struct {
	// This parameter is required.
	Aliuid *int64 `json:"aliuid,omitempty" xml:"aliuid,omitempty"`
	// This parameter is required.
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
}

func (s CheckCodeRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckCodeRequest) GoString() string {
	return s.String()
}

func (s *CheckCodeRequest) GetAliuid() *int64 {
	return s.Aliuid
}

func (s *CheckCodeRequest) GetCode() *string {
	return s.Code
}

func (s *CheckCodeRequest) SetAliuid(v int64) *CheckCodeRequest {
	s.Aliuid = &v
	return s
}

func (s *CheckCodeRequest) SetCode(v string) *CheckCodeRequest {
	s.Code = &v
	return s
}

func (s *CheckCodeRequest) Validate() error {
	return dara.Validate(s)
}
