// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpUpdateTemplateRuleStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *SddpUpdateTemplateRuleStatusResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SddpUpdateTemplateRuleStatusResponseBody
	GetSuccess() *bool
}

type SddpUpdateTemplateRuleStatusResponseBody struct {
	// The unique identifier of the request. You can use this ID to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the switch update and rule publishing for the model are successful. A value of true indicates success.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SddpUpdateTemplateRuleStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpUpdateTemplateRuleStatusResponseBody) GoString() string {
	return s.String()
}

func (s *SddpUpdateTemplateRuleStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpUpdateTemplateRuleStatusResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SddpUpdateTemplateRuleStatusResponseBody) SetRequestId(v string) *SddpUpdateTemplateRuleStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusResponseBody) SetSuccess(v bool) *SddpUpdateTemplateRuleStatusResponseBody {
	s.Success = &v
	return s
}

func (s *SddpUpdateTemplateRuleStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
