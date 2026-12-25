// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVerifyItsmOperatorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *VerifyItsmOperatorResponseBodyData) *VerifyItsmOperatorResponseBody
	GetData() *VerifyItsmOperatorResponseBodyData
	SetRequestId(v string) *VerifyItsmOperatorResponseBody
	GetRequestId() *string
}

type VerifyItsmOperatorResponseBody struct {
	Data *VerifyItsmOperatorResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// example:
	//
	// A1B2C3D4-E5F6-47A8-9B01-C2D3E4F56789
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s VerifyItsmOperatorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s VerifyItsmOperatorResponseBody) GoString() string {
	return s.String()
}

func (s *VerifyItsmOperatorResponseBody) GetData() *VerifyItsmOperatorResponseBodyData {
	return s.Data
}

func (s *VerifyItsmOperatorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *VerifyItsmOperatorResponseBody) SetData(v *VerifyItsmOperatorResponseBodyData) *VerifyItsmOperatorResponseBody {
	s.Data = v
	return s
}

func (s *VerifyItsmOperatorResponseBody) SetRequestId(v string) *VerifyItsmOperatorResponseBody {
	s.RequestId = &v
	return s
}

func (s *VerifyItsmOperatorResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type VerifyItsmOperatorResponseBodyData struct {
	// example:
	//
	// 李明
	Operator *string `json:"operator,omitempty" xml:"operator,omitempty"`
	// example:
	//
	// [REDACTED JWT]
	Token *string `json:"token,omitempty" xml:"token,omitempty"`
}

func (s VerifyItsmOperatorResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s VerifyItsmOperatorResponseBodyData) GoString() string {
	return s.String()
}

func (s *VerifyItsmOperatorResponseBodyData) GetOperator() *string {
	return s.Operator
}

func (s *VerifyItsmOperatorResponseBodyData) GetToken() *string {
	return s.Token
}

func (s *VerifyItsmOperatorResponseBodyData) SetOperator(v string) *VerifyItsmOperatorResponseBodyData {
	s.Operator = &v
	return s
}

func (s *VerifyItsmOperatorResponseBodyData) SetToken(v string) *VerifyItsmOperatorResponseBodyData {
	s.Token = &v
	return s
}

func (s *VerifyItsmOperatorResponseBodyData) Validate() error {
	return dara.Validate(s)
}
