// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSetPayAsYouGoQuotaRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SetPayAsYouGoQuotaRuleResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *SetPayAsYouGoQuotaRuleResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *SetPayAsYouGoQuotaRuleResponseBody
	GetMessage() *string
	SetRequestId(v string) *SetPayAsYouGoQuotaRuleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SetPayAsYouGoQuotaRuleResponseBody
	GetSuccess() *bool
}

type SetPayAsYouGoQuotaRuleResponseBody struct {
	// The response status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// BB521414-5D38-5E66-AA66-963B2B4200E2
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s SetPayAsYouGoQuotaRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SetPayAsYouGoQuotaRuleResponseBody) GoString() string {
	return s.String()
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) GetCode() *string {
	return s.Code
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) SetCode(v string) *SetPayAsYouGoQuotaRuleResponseBody {
	s.Code = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) SetHttpStatusCode(v int32) *SetPayAsYouGoQuotaRuleResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) SetMessage(v string) *SetPayAsYouGoQuotaRuleResponseBody {
	s.Message = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) SetRequestId(v string) *SetPayAsYouGoQuotaRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) SetSuccess(v bool) *SetPayAsYouGoQuotaRuleResponseBody {
	s.Success = &v
	return s
}

func (s *SetPayAsYouGoQuotaRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
