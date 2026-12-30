// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveCodeCommonUseLogResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SaveCodeCommonUseLogResponseBody
	GetCode() *string
	SetData(v bool) *SaveCodeCommonUseLogResponseBody
	GetData() *bool
	SetMsg(v string) *SaveCodeCommonUseLogResponseBody
	GetMsg() *string
}

type SaveCodeCommonUseLogResponseBody struct {
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	Data *bool   `json:"data,omitempty" xml:"data,omitempty"`
	Msg  *string `json:"msg,omitempty" xml:"msg,omitempty"`
}

func (s SaveCodeCommonUseLogResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SaveCodeCommonUseLogResponseBody) GoString() string {
	return s.String()
}

func (s *SaveCodeCommonUseLogResponseBody) GetCode() *string {
	return s.Code
}

func (s *SaveCodeCommonUseLogResponseBody) GetData() *bool {
	return s.Data
}

func (s *SaveCodeCommonUseLogResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *SaveCodeCommonUseLogResponseBody) SetCode(v string) *SaveCodeCommonUseLogResponseBody {
	s.Code = &v
	return s
}

func (s *SaveCodeCommonUseLogResponseBody) SetData(v bool) *SaveCodeCommonUseLogResponseBody {
	s.Data = &v
	return s
}

func (s *SaveCodeCommonUseLogResponseBody) SetMsg(v string) *SaveCodeCommonUseLogResponseBody {
	s.Msg = &v
	return s
}

func (s *SaveCodeCommonUseLogResponseBody) Validate() error {
	return dara.Validate(s)
}
