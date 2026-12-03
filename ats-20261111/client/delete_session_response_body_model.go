// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSessionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DeleteSessionResponseBodyData) *DeleteSessionResponseBody
	GetData() *DeleteSessionResponseBodyData
	SetRequestId(v string) *DeleteSessionResponseBody
	GetRequestId() *string
}

type DeleteSessionResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *DeleteSessionResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DeleteSessionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSessionResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSessionResponseBody) GetData() *DeleteSessionResponseBodyData {
	return s.Data
}

func (s *DeleteSessionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSessionResponseBody) SetData(v *DeleteSessionResponseBodyData) *DeleteSessionResponseBody {
	s.Data = v
	return s
}

func (s *DeleteSessionResponseBody) SetRequestId(v string) *DeleteSessionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSessionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteSessionResponseBodyData struct {
	// 会话 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b2a5b118-684c-513f-80c0-5265081790a8
	SessionId *string `json:"SessionId,omitempty" xml:"SessionId,omitempty"`
}

func (s DeleteSessionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DeleteSessionResponseBodyData) GoString() string {
	return s.String()
}

func (s *DeleteSessionResponseBodyData) GetSessionId() *string {
	return s.SessionId
}

func (s *DeleteSessionResponseBodyData) SetSessionId(v string) *DeleteSessionResponseBodyData {
	s.SessionId = &v
	return s
}

func (s *DeleteSessionResponseBodyData) Validate() error {
	return dara.Validate(s)
}
