// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAiFunctionResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDt(v string) *GetAiFunctionResultRequest
	GetDt() *string
}

type GetAiFunctionResultRequest struct {
	// This parameter is required.
	Dt *string `json:"dt,omitempty" xml:"dt,omitempty"`
}

func (s GetAiFunctionResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAiFunctionResultRequest) GoString() string {
	return s.String()
}

func (s *GetAiFunctionResultRequest) GetDt() *string {
	return s.Dt
}

func (s *GetAiFunctionResultRequest) SetDt(v string) *GetAiFunctionResultRequest {
	s.Dt = &v
	return s
}

func (s *GetAiFunctionResultRequest) Validate() error {
	return dara.Validate(s)
}
