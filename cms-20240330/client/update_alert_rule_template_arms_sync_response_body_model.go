// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAlertRuleTemplateArmsSyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateAlertRuleTemplateArmsSyncResponseBodyData) *UpdateAlertRuleTemplateArmsSyncResponseBody
	GetData() *UpdateAlertRuleTemplateArmsSyncResponseBodyData
	SetRequestId(v string) *UpdateAlertRuleTemplateArmsSyncResponseBody
	GetRequestId() *string
}

type UpdateAlertRuleTemplateArmsSyncResponseBody struct {
	// The synchronization statistics for ARMS alert rule templates.
	Data *UpdateAlertRuleTemplateArmsSyncResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// d29a5326-8f4c-4b6c-9131-15c8f5a9bc50
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateAlertRuleTemplateArmsSyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateArmsSyncResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBody) GetData() *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	return s.Data
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBody) SetData(v *UpdateAlertRuleTemplateArmsSyncResponseBodyData) *UpdateAlertRuleTemplateArmsSyncResponseBody {
	s.Data = v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBody) SetRequestId(v string) *UpdateAlertRuleTemplateArmsSyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateAlertRuleTemplateArmsSyncResponseBodyData struct {
	// The number of ARMS alert rule templates that failed to be converted to CloudMonitor 2.0 templates.
	//
	// example:
	//
	// 1
	ConvertFailed *int32 `json:"convertFailed,omitempty" xml:"convertFailed,omitempty"`
	// The number of ARMS alert rule templates for which exceptions occurred when querying, creating, or updating CloudMonitor 2.0 templates.
	//
	// example:
	//
	// 1
	Failed *int32 `json:"failed,omitempty" xml:"failed,omitempty"`
	// The number of ARMS alert rule templates skipped during the synchronization.
	//
	// example:
	//
	// 0
	Skipped *int32 `json:"skipped,omitempty" xml:"skipped,omitempty"`
	// The number of CloudMonitor 2.0 alert rule templates created during the synchronization.
	//
	// example:
	//
	// 6
	Success *int32 `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of ARMS alert rule templates under the current user queried at the beginning of the synchronization.
	//
	// example:
	//
	// 10
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
	// The number of existing CloudMonitor 2.0 alert rule templates updated during the synchronization.
	//
	// example:
	//
	// 2
	Updated *int32 `json:"updated,omitempty" xml:"updated,omitempty"`
}

func (s UpdateAlertRuleTemplateArmsSyncResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateAlertRuleTemplateArmsSyncResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetConvertFailed() *int32 {
	return s.ConvertFailed
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetFailed() *int32 {
	return s.Failed
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetSkipped() *int32 {
	return s.Skipped
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetSuccess() *int32 {
	return s.Success
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) GetUpdated() *int32 {
	return s.Updated
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetConvertFailed(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.ConvertFailed = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetFailed(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.Failed = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetSkipped(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.Skipped = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetSuccess(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.Success = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetTotal(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.Total = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) SetUpdated(v int32) *UpdateAlertRuleTemplateArmsSyncResponseBodyData {
	s.Updated = &v
	return s
}

func (s *UpdateAlertRuleTemplateArmsSyncResponseBodyData) Validate() error {
	return dara.Validate(s)
}
