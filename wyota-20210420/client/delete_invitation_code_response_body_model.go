// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteInvitationCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteInvitationCodeResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteInvitationCodeResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteInvitationCodeResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteInvitationCodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteInvitationCodeResponseBody
	GetSuccess() *bool
}

type DeleteInvitationCodeResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message to troubleshoot the issue.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values: true: The call was successful. false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteInvitationCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteInvitationCodeResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteInvitationCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteInvitationCodeResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteInvitationCodeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteInvitationCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteInvitationCodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteInvitationCodeResponseBody) SetCode(v string) *DeleteInvitationCodeResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteInvitationCodeResponseBody) SetHttpStatusCode(v int32) *DeleteInvitationCodeResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteInvitationCodeResponseBody) SetMessage(v string) *DeleteInvitationCodeResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteInvitationCodeResponseBody) SetRequestId(v string) *DeleteInvitationCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteInvitationCodeResponseBody) SetSuccess(v bool) *DeleteInvitationCodeResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteInvitationCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
