// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWorkspaceCrossAccountAcrConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetCode() *string
	SetData(v interface{}) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetData() interface{}
	SetHttpStatusCode(v int32) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteWorkspaceCrossAccountAcrConfigResponseBody
	GetSuccess() *bool
}

type DeleteWorkspaceCrossAccountAcrConfigResponseBody struct {
	// The business status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The value is null upon successful deletion.
	//
	// example:
	//
	// null
	Data interface{} `json:"data,omitempty" xml:"data,omitempty"`
	// The HTTP status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345678-1234-1234-1234-123456789012
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s DeleteWorkspaceCrossAccountAcrConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteWorkspaceCrossAccountAcrConfigResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetData() interface{} {
	return s.Data
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetCode(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetData(v interface{}) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.Data = v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetHttpStatusCode(v int32) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetMessage(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetRequestId(v string) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) SetSuccess(v bool) *DeleteWorkspaceCrossAccountAcrConfigResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteWorkspaceCrossAccountAcrConfigResponseBody) Validate() error {
	return dara.Validate(s)
}
