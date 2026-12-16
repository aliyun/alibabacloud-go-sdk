// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserClawResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DeleteUserClawResponseBodyData) *DeleteUserClawResponseBody
	GetData() *DeleteUserClawResponseBodyData
	SetRequestId(v string) *DeleteUserClawResponseBody
	GetRequestId() *string
}

type DeleteUserClawResponseBody struct {
	Data *DeleteUserClawResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// example:
	//
	// 32A73759-4C0F-4801-BE98-901223ACEE9A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteUserClawResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserClawResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteUserClawResponseBody) GetData() *DeleteUserClawResponseBodyData {
	return s.Data
}

func (s *DeleteUserClawResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteUserClawResponseBody) SetData(v *DeleteUserClawResponseBodyData) *DeleteUserClawResponseBody {
	s.Data = v
	return s
}

func (s *DeleteUserClawResponseBody) SetRequestId(v string) *DeleteUserClawResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteUserClawResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteUserClawResponseBodyData struct {
	// example:
	//
	// b7e2f9a4c1d84e6f9a0b3c5d7e8f1a2b
	ClawId *string `json:"ClawId,omitempty" xml:"ClawId,omitempty"`
}

func (s DeleteUserClawResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserClawResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteUserClawResponseBodyData) GetClawId() *string {
	return s.ClawId
}

func (s *DeleteUserClawResponseBodyData) SetClawId(v string) *DeleteUserClawResponseBodyData {
	s.ClawId = &v
	return s
}

func (s *DeleteUserClawResponseBodyData) Validate() error {
	return dara.Validate(s)
}
