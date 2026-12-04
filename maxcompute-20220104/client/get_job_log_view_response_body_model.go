// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobLogViewResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *GetJobLogViewResponseBody
	GetData() *string
	SetHttpCode(v int32) *GetJobLogViewResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobLogViewResponseBody
	GetRequestId() *string
}

type GetJobLogViewResponseBody struct {
	Data      *string `json:"data,omitempty" xml:"data,omitempty"`
	HttpCode  *int32  `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobLogViewResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobLogViewResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobLogViewResponseBody) GetData() *string {
	return s.Data
}

func (s *GetJobLogViewResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobLogViewResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobLogViewResponseBody) SetData(v string) *GetJobLogViewResponseBody {
	s.Data = &v
	return s
}

func (s *GetJobLogViewResponseBody) SetHttpCode(v int32) *GetJobLogViewResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobLogViewResponseBody) SetRequestId(v string) *GetJobLogViewResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobLogViewResponseBody) Validate() error {
	return dara.Validate(s)
}
