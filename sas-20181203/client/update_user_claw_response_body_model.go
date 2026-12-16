// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateUserClawResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateUserClawResponseBodyData) *UpdateUserClawResponseBody
	GetData() *UpdateUserClawResponseBodyData
	SetRequestId(v string) *UpdateUserClawResponseBody
	GetRequestId() *string
}

type UpdateUserClawResponseBody struct {
	Data *UpdateUserClawResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// 32A73759-4C0F-4801-BE98-901223ACEE9A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateUserClawResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateUserClawResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateUserClawResponseBody) GetData() *UpdateUserClawResponseBodyData {
	return s.Data
}

func (s *UpdateUserClawResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateUserClawResponseBody) SetData(v *UpdateUserClawResponseBodyData) *UpdateUserClawResponseBody {
	s.Data = v
	return s
}

func (s *UpdateUserClawResponseBody) SetRequestId(v string) *UpdateUserClawResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateUserClawResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateUserClawResponseBodyData struct {
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
}

func (s UpdateUserClawResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateUserClawResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateUserClawResponseBodyData) GetClawId() *string {
	return s.ClawId
}

func (s *UpdateUserClawResponseBodyData) SetClawId(v string) *UpdateUserClawResponseBodyData {
	s.ClawId = &v
	return s
}

func (s *UpdateUserClawResponseBodyData) Validate() error {
	return dara.Validate(s)
}
