// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBusinessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessId(v int64) *CreateBusinessResponseBody
	GetBusinessId() *int64
	SetErrorCode(v string) *CreateBusinessResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *CreateBusinessResponseBody
	GetErrorMessage() *string
	SetHttpStatusCode(v int32) *CreateBusinessResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *CreateBusinessResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateBusinessResponseBody
	GetSuccess() *bool
}

type CreateBusinessResponseBody struct {
	// The ID of the workflow.
	//
	// example:
	//
	// 100001
	BusinessId *int64 `json:"BusinessId,omitempty" xml:"BusinessId,omitempty"`
	// The error code. Valid values:
	//
	// - If the request is successful, the ErrorCode parameter is not returned.
	//
	// - If the request fails, the ErrorCode parameter is returned.
	//
	// For more information, see the error code list in this topic.
	//
	// example:
	//
	// Invalid.Tenant.ConnectionNotExists
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// The connection does not exist.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The unique ID of the request. You can use the ID to troubleshoot issues when an error occurs.
	//
	// example:
	//
	// 0000-ABCD-EFG****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CreateBusinessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateBusinessResponseBody) GoString() string {
	return s.String()
}

func (s *CreateBusinessResponseBody) GetBusinessId() *int64 {
	return s.BusinessId
}

func (s *CreateBusinessResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *CreateBusinessResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *CreateBusinessResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateBusinessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateBusinessResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateBusinessResponseBody) SetBusinessId(v int64) *CreateBusinessResponseBody {
	s.BusinessId = &v
	return s
}

func (s *CreateBusinessResponseBody) SetErrorCode(v string) *CreateBusinessResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *CreateBusinessResponseBody) SetErrorMessage(v string) *CreateBusinessResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *CreateBusinessResponseBody) SetHttpStatusCode(v int32) *CreateBusinessResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateBusinessResponseBody) SetRequestId(v string) *CreateBusinessResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateBusinessResponseBody) SetSuccess(v bool) *CreateBusinessResponseBody {
	s.Success = &v
	return s
}

func (s *CreateBusinessResponseBody) Validate() error {
	return dara.Validate(s)
}
