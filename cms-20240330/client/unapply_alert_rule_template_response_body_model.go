// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnapplyAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UnapplyAlertRuleTemplateResponseBodyData) *UnapplyAlertRuleTemplateResponseBody
	GetData() *UnapplyAlertRuleTemplateResponseBodyData
	SetRequestId(v string) *UnapplyAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type UnapplyAlertRuleTemplateResponseBody struct {
	// The processing result of the cancellation, including the alert rule count and processing details. Synchronous calls return the current processing result, while asynchronous calls return the initial result first.
	Data *UnapplyAlertRuleTemplateResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 5d0e6598-1d1b-47b8-a701-e1d45c080101
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UnapplyAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UnapplyAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *UnapplyAlertRuleTemplateResponseBody) GetData() *UnapplyAlertRuleTemplateResponseBodyData {
	return s.Data
}

func (s *UnapplyAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UnapplyAlertRuleTemplateResponseBody) SetData(v *UnapplyAlertRuleTemplateResponseBodyData) *UnapplyAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBody) SetRequestId(v string) *UnapplyAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UnapplyAlertRuleTemplateResponseBodyData struct {
	// The number of rules that failed to be converted. This field is 0 in the cancellation process.
	//
	// example:
	//
	// 0
	ConvertFailed *string `json:"convertFailed,omitempty" xml:"convertFailed,omitempty"`
	// The list of alert rule templates in the result. An empty list is returned for the cancellation.
	Data []*AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The failure count. If a deletion fails or an entire batch is rejected, the count is calculated based on the number of involved rules. If an exception is thrown when querying the rules to be deleted, the count is 1.
	//
	// example:
	//
	// 1
	Failed *string `json:"failed,omitempty" xml:"failed,omitempty"`
	// The list of processing details for the cancellation, which records information such as query exceptions, entire batch rejections, or deletion failures.
	Messages []*string `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The number of skipped rules counted in the result. This field is 0 in the cancellation process.
	//
	// example:
	//
	// 0
	Skipped *string `json:"skipped,omitempty" xml:"skipped,omitempty"`
	// The number of submitted alert rules in the batches that are successfully returned by the downstream batch deletion.
	//
	// example:
	//
	// 0
	Success *string `json:"success,omitempty" xml:"success,omitempty"`
	// The number of alert rules included in the current cancellation after querying and filtering.
	//
	// example:
	//
	// 1
	Total *string `json:"total,omitempty" xml:"total,omitempty"`
	// The number of updated rules. This field is 0 in the cancellation process.
	//
	// example:
	//
	// 0
	Updated *string `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s UnapplyAlertRuleTemplateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UnapplyAlertRuleTemplateResponseBodyData) GoString() string {
	return s.String()
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetConvertFailed() *string {
	return s.ConvertFailed
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetData() []*AlertRuleTemplate {
	return s.Data
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetFailed() *string {
	return s.Failed
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetMessages() []*string {
	return s.Messages
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetSkipped() *string {
	return s.Skipped
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetSuccess() *string {
	return s.Success
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetTotal() *string {
	return s.Total
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) GetUpdated() *string {
	return s.Updated
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetConvertFailed(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.ConvertFailed = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetData(v []*AlertRuleTemplate) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Data = v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetFailed(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Failed = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetMessages(v []*string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Messages = v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetSkipped(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Skipped = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetSuccess(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Success = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetTotal(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Total = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) SetUpdated(v string) *UnapplyAlertRuleTemplateResponseBodyData {
	s.Updated = &v
	return s
}

func (s *UnapplyAlertRuleTemplateResponseBodyData) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
