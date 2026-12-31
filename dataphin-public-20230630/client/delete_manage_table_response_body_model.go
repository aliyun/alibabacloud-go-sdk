// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManageTableResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteManageTableResponseBody
	GetCode() *string
	SetData(v bool) *DeleteManageTableResponseBody
	GetData() *bool
	SetHttpStatusCode(v int32) *DeleteManageTableResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteManageTableResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteManageTableResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteManageTableResponseBody
	GetSuccess() *bool
}

type DeleteManageTableResponseBody struct {
	// The backend status code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Indicates whether the deletion is successful.
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend response error details.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteManageTableResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteManageTableResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteManageTableResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteManageTableResponseBody) GetData() *bool {
	return s.Data
}

func (s *DeleteManageTableResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteManageTableResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteManageTableResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteManageTableResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteManageTableResponseBody) SetCode(v string) *DeleteManageTableResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteManageTableResponseBody) SetData(v bool) *DeleteManageTableResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteManageTableResponseBody) SetHttpStatusCode(v int32) *DeleteManageTableResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteManageTableResponseBody) SetMessage(v string) *DeleteManageTableResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteManageTableResponseBody) SetRequestId(v string) *DeleteManageTableResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteManageTableResponseBody) SetSuccess(v bool) *DeleteManageTableResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteManageTableResponseBody) Validate() error {
	return dara.Validate(s)
}
