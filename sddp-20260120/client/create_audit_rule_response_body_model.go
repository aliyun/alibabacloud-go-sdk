// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAuditRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int32) *CreateAuditRuleResponseBody
	GetId() *int32
	SetRequestId(v string) *CreateAuditRuleResponseBody
	GetRequestId() *string
}

type CreateAuditRuleResponseBody struct {
	// The unique ID of the saved sensitive data detection rule.
	//
	// example:
	//
	// 268
	Id *int32 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The request ID. You can use this ID to locate and troubleshoot request issues.
	//
	// example:
	//
	// 769FB3C1-F4C9-4******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateAuditRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAuditRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateAuditRuleResponseBody) GetId() *int32 {
	return s.Id
}

func (s *CreateAuditRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateAuditRuleResponseBody) SetId(v int32) *CreateAuditRuleResponseBody {
	s.Id = &v
	return s
}

func (s *CreateAuditRuleResponseBody) SetRequestId(v string) *CreateAuditRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateAuditRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
