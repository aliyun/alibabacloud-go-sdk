// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableMetadataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *RefreshTableMetadataResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *RefreshTableMetadataResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *RefreshTableMetadataResponseBody
	GetMessage() *string
	SetRequestId(v string) *RefreshTableMetadataResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *RefreshTableMetadataResponseBody
	GetSuccess() *bool
}

type RefreshTableMetadataResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend exception details.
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

func (s RefreshTableMetadataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableMetadataResponseBody) GoString() string {
	return s.String()
}

func (s *RefreshTableMetadataResponseBody) GetCode() *string {
	return s.Code
}

func (s *RefreshTableMetadataResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *RefreshTableMetadataResponseBody) GetMessage() *string {
	return s.Message
}

func (s *RefreshTableMetadataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RefreshTableMetadataResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *RefreshTableMetadataResponseBody) SetCode(v string) *RefreshTableMetadataResponseBody {
	s.Code = &v
	return s
}

func (s *RefreshTableMetadataResponseBody) SetHttpStatusCode(v int32) *RefreshTableMetadataResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *RefreshTableMetadataResponseBody) SetMessage(v string) *RefreshTableMetadataResponseBody {
	s.Message = &v
	return s
}

func (s *RefreshTableMetadataResponseBody) SetRequestId(v string) *RefreshTableMetadataResponseBody {
	s.RequestId = &v
	return s
}

func (s *RefreshTableMetadataResponseBody) SetSuccess(v bool) *RefreshTableMetadataResponseBody {
	s.Success = &v
	return s
}

func (s *RefreshTableMetadataResponseBody) Validate() error {
	return dara.Validate(s)
}
