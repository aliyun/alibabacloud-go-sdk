// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendRcsMessageResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendRcsMessageResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendRcsMessageResponseBody
	GetCode() *string
	SetMessage(v string) *SendRcsMessageResponseBody
	GetMessage() *string
	SetModel(v map[string]interface{}) *SendRcsMessageResponseBody
	GetModel() map[string]interface{}
	SetRequestId(v string) *SendRcsMessageResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendRcsMessageResponseBody
	GetSuccess() *bool
}

type SendRcsMessageResponseBody struct {
	// The diagnostic information returned when partial permission verification fails, used to troubleshoot denied operations. Restrict access scope and mask sensitive information when logging.
	//
	// example:
	//
	// {"AuthAction":"dysms:SendRcsMessage"}
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request processing result code. Returns OK when accepted successfully. If the call fails, troubleshoot the cause based on the error code. For example, InvalidParameter indicates invalid request parameters.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request processing result for troubleshooting reference. Determine the acceptance result based on Success and Code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The business result returned when the request is accepted successfully. Save the original value of the messageId field to associate subsequent message status receipts. If a successful response lacks this field, keep the RequestId for verification to avoid automatic resending.
	//
	// example:
	//
	// {"messageId":"52ea74aa-bf6a-4c33-b995-7bdb0204f661"}
	Model map[string]interface{} `json:"Model,omitempty" xml:"Model,omitempty"`
	// The request ID of this API call. Save this value for troubleshooting. Use Model.messageId to associate message receipts.
	//
	// example:
	//
	// B7418E45-4A09-4A9B-8B07-3E9233012F12
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the send request has been accepted. A value of true and a Code of OK indicate that the platform has accepted the request. Refer to the corresponding status receipt to check whether the message is delivered or read.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SendRcsMessageResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendRcsMessageResponseBody) GoString() string {
	return s.String()
}

func (s *SendRcsMessageResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendRcsMessageResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendRcsMessageResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendRcsMessageResponseBody) GetModel() map[string]interface{} {
	return s.Model
}

func (s *SendRcsMessageResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendRcsMessageResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendRcsMessageResponseBody) SetAccessDeniedDetail(v string) *SendRcsMessageResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetCode(v string) *SendRcsMessageResponseBody {
	s.Code = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetMessage(v string) *SendRcsMessageResponseBody {
	s.Message = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetModel(v map[string]interface{}) *SendRcsMessageResponseBody {
	s.Model = v
	return s
}

func (s *SendRcsMessageResponseBody) SetRequestId(v string) *SendRcsMessageResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendRcsMessageResponseBody) SetSuccess(v bool) *SendRcsMessageResponseBody {
	s.Success = &v
	return s
}

func (s *SendRcsMessageResponseBody) Validate() error {
	return dara.Validate(s)
}
