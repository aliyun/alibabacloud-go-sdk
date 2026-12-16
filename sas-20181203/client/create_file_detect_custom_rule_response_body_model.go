// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateFileDetectCustomRuleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *CreateFileDetectCustomRuleResponseBody
	GetId() *int64
	SetRequestId(v string) *CreateFileDetectCustomRuleResponseBody
	GetRequestId() *string
}

type CreateFileDetectCustomRuleResponseBody struct {
	// example:
	//
	// 381**
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// example:
	//
	// 1383B0DB-D5D6-4B0C-9E6B-75939C8E67FE
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateFileDetectCustomRuleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateFileDetectCustomRuleResponseBody) GoString() string {
	return s.String()
}

func (s *CreateFileDetectCustomRuleResponseBody) GetId() *int64 {
	return s.Id
}

func (s *CreateFileDetectCustomRuleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateFileDetectCustomRuleResponseBody) SetId(v int64) *CreateFileDetectCustomRuleResponseBody {
	s.Id = &v
	return s
}

func (s *CreateFileDetectCustomRuleResponseBody) SetRequestId(v string) *CreateFileDetectCustomRuleResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateFileDetectCustomRuleResponseBody) Validate() error {
	return dara.Validate(s)
}
