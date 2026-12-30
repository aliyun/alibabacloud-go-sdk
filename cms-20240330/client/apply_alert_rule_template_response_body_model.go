// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAlertRuleTemplateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ApplyAlertRuleTemplateResponseBodyData) *ApplyAlertRuleTemplateResponseBody
	GetData() *ApplyAlertRuleTemplateResponseBodyData
	SetRequestId(v string) *ApplyAlertRuleTemplateResponseBody
	GetRequestId() *string
}

type ApplyAlertRuleTemplateResponseBody struct {
	// The application result of the alert rule template. When executed synchronously, this includes the rule processing statistics, processing details, and information about the successfully applied templates.
	Data *ApplyAlertRuleTemplateResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The unique identifier of the request.
	//
	// example:
	//
	// 18A2B3C4-123A-4B56-8C90-00ABCDEF0123
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ApplyAlertRuleTemplateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ApplyAlertRuleTemplateResponseBody) GoString() string {
	return s.String()
}

func (s *ApplyAlertRuleTemplateResponseBody) GetData() *ApplyAlertRuleTemplateResponseBodyData {
	return s.Data
}

func (s *ApplyAlertRuleTemplateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ApplyAlertRuleTemplateResponseBody) SetData(v *ApplyAlertRuleTemplateResponseBodyData) *ApplyAlertRuleTemplateResponseBody {
	s.Data = v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBody) SetRequestId(v string) *ApplyAlertRuleTemplateResponseBody {
	s.RequestId = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ApplyAlertRuleTemplateResponseBodyData struct {
	// The number of failures recorded during the template conversion phase.
	//
	// example:
	//
	// 0
	ConvertFailed *string `json:"convertFailed,omitempty" xml:"convertFailed,omitempty"`
	// The list of template information corresponding to the alert rules that are successfully created or updated. This list is empty when no rules are successfully created or updated.
	Data []*AlertRuleTemplate `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
	// The number of alert rules that fail to be applied.
	//
	// example:
	//
	// 1
	Failed *string `json:"failed,omitempty" xml:"failed,omitempty"`
	// The list of processing details, such as the reasons for filter misses or alert rule delivery failures. This list is empty when there are no details.
	Messages []*string `json:"messages,omitempty" xml:"messages,omitempty" type:"Repeated"`
	// The number of alert rules that are skipped during the current processing.
	//
	// example:
	//
	// 0
	Skipped *string `json:"skipped,omitempty" xml:"skipped,omitempty"`
	// The number of alert rules that are successfully created.
	//
	// example:
	//
	// 1
	Success *string `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of alert rules that enter the application process after conversion.
	//
	// example:
	//
	// 3
	Total *string `json:"total,omitempty" xml:"total,omitempty"`
	// The number of existing alert rules that are successfully updated.
	//
	// example:
	//
	// 1
	Updated *string `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s ApplyAlertRuleTemplateResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ApplyAlertRuleTemplateResponseBodyData) GoString() string {
	return s.String()
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetConvertFailed() *string {
	return s.ConvertFailed
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetData() []*AlertRuleTemplate {
	return s.Data
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetFailed() *string {
	return s.Failed
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetMessages() []*string {
	return s.Messages
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetSkipped() *string {
	return s.Skipped
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetSuccess() *string {
	return s.Success
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetTotal() *string {
	return s.Total
}

func (s *ApplyAlertRuleTemplateResponseBodyData) GetUpdated() *string {
	return s.Updated
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetConvertFailed(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.ConvertFailed = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetData(v []*AlertRuleTemplate) *ApplyAlertRuleTemplateResponseBodyData {
	s.Data = v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetFailed(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Failed = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetMessages(v []*string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Messages = v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetSkipped(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Skipped = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetSuccess(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Success = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetTotal(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Total = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) SetUpdated(v string) *ApplyAlertRuleTemplateResponseBodyData {
	s.Updated = &v
	return s
}

func (s *ApplyAlertRuleTemplateResponseBodyData) Validate() error {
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
