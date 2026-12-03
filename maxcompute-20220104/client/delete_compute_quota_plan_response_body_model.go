// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteComputeQuotaPlanResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v string) *DeleteComputeQuotaPlanResponseBody
	GetData() *string
	SetErrorCode(v string) *DeleteComputeQuotaPlanResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *DeleteComputeQuotaPlanResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *DeleteComputeQuotaPlanResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *DeleteComputeQuotaPlanResponseBody
	GetRequestId() *string
}

type DeleteComputeQuotaPlanResponseBody struct {
	// The response data.
	//
	// example:
	//
	// success
	Data *string `json:"data,omitempty" xml:"data,omitempty"`
	// The error code.
	//
	// example:
	//
	// OBJECT_NOT_EXIST
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// 0A3B1E82006A23A918C70905BF08AEC7
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// - 1xx: Informational - The request was received and is being processed.
	//
	// - 2xx: Success - The request was successfully received, understood, and accepted by the server.
	//
	// - 3xx: Redirection - The request was redirected, and further action is required to complete it.
	//
	// - 4xx: Client error - The request contains bad syntax, invalid parameters, or cannot be fulfilled.
	//
	// - 5xx: Server error - The server failed to fulfill the request due to other reasons.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0b87b7a316654730544735643e9200
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteComputeQuotaPlanResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteComputeQuotaPlanResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteComputeQuotaPlanResponseBody) GetData() *string {
	return s.Data
}

func (s *DeleteComputeQuotaPlanResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *DeleteComputeQuotaPlanResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DeleteComputeQuotaPlanResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *DeleteComputeQuotaPlanResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteComputeQuotaPlanResponseBody) SetData(v string) *DeleteComputeQuotaPlanResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteComputeQuotaPlanResponseBody) SetErrorCode(v string) *DeleteComputeQuotaPlanResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *DeleteComputeQuotaPlanResponseBody) SetErrorMsg(v string) *DeleteComputeQuotaPlanResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *DeleteComputeQuotaPlanResponseBody) SetHttpCode(v int32) *DeleteComputeQuotaPlanResponseBody {
	s.HttpCode = &v
	return s
}

func (s *DeleteComputeQuotaPlanResponseBody) SetRequestId(v string) *DeleteComputeQuotaPlanResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteComputeQuotaPlanResponseBody) Validate() error {
	return dara.Validate(s)
}
