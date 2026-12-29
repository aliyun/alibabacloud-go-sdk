// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetQuotaApplicationProgressInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDynamicCode(v string) *GetQuotaApplicationProgressInfoResponseBody
	GetDynamicCode() *string
	SetDynamicMessage(v string) *GetQuotaApplicationProgressInfoResponseBody
	GetDynamicMessage() *string
	SetErrorCode(v string) *GetQuotaApplicationProgressInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetQuotaApplicationProgressInfoResponseBody
	GetErrorMsg() *string
	SetHttpStatusCode(v int32) *GetQuotaApplicationProgressInfoResponseBody
	GetHttpStatusCode() *int32
	SetModule(v *GetQuotaApplicationProgressInfoResponseBodyModule) *GetQuotaApplicationProgressInfoResponseBody
	GetModule() *GetQuotaApplicationProgressInfoResponseBodyModule
	SetRequestId(v string) *GetQuotaApplicationProgressInfoResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetQuotaApplicationProgressInfoResponseBody
	GetSuccess() *bool
}

type GetQuotaApplicationProgressInfoResponseBody struct {
	// example:
	//
	// PARAMETER.ILLEGALL
	DynamicCode *string `json:"DynamicCode,omitempty" xml:"DynamicCode,omitempty"`
	// example:
	//
	// Parameter[%s] is required.
	DynamicMessage *string `json:"DynamicMessage,omitempty" xml:"DynamicMessage,omitempty"`
	// example:
	//
	// RAM.PERMISSION.DENIED
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// You are not authorized to do this action or the API input parameter is invalid.
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// example:
	//
	// 200
	HttpStatusCode *int32                                             `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	Module         *GetQuotaApplicationProgressInfoResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// example:
	//
	// CB38DDF9-B1E0-48C1-9966-19C443C2841E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetQuotaApplicationProgressInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetDynamicCode() *string {
	return s.DynamicCode
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetDynamicMessage() *string {
	return s.DynamicMessage
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetModule() *GetQuotaApplicationProgressInfoResponseBodyModule {
	return s.Module
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetQuotaApplicationProgressInfoResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetDynamicCode(v string) *GetQuotaApplicationProgressInfoResponseBody {
	s.DynamicCode = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetDynamicMessage(v string) *GetQuotaApplicationProgressInfoResponseBody {
	s.DynamicMessage = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetErrorCode(v string) *GetQuotaApplicationProgressInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetErrorMsg(v string) *GetQuotaApplicationProgressInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetHttpStatusCode(v int32) *GetQuotaApplicationProgressInfoResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetModule(v *GetQuotaApplicationProgressInfoResponseBodyModule) *GetQuotaApplicationProgressInfoResponseBody {
	s.Module = v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetRequestId(v string) *GetQuotaApplicationProgressInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) SetSuccess(v bool) *GetQuotaApplicationProgressInfoResponseBody {
	s.Success = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaApplicationProgressInfoResponseBodyModule struct {
	// example:
	//
	// 6b0e2312-6d38-4cd4-a03e-8a429d90e7a2
	ApplicationId             *string                                                                     `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	EstimatedApprovalDuration *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration `json:"EstimatedApprovalDuration,omitempty" xml:"EstimatedApprovalDuration,omitempty" type:"Struct"`
	// example:
	//
	// 84
	Percent      *int32                                                         `json:"Percent,omitempty" xml:"Percent,omitempty"`
	ReminderInfo *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo `json:"ReminderInfo,omitempty" xml:"ReminderInfo,omitempty" type:"Struct"`
	// example:
	//
	// Process
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetQuotaApplicationProgressInfoResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) GetEstimatedApprovalDuration() *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration {
	return s.EstimatedApprovalDuration
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) GetPercent() *int32 {
	return s.Percent
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) GetReminderInfo() *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo {
	return s.ReminderInfo
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) GetStatus() *string {
	return s.Status
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) SetApplicationId(v string) *GetQuotaApplicationProgressInfoResponseBodyModule {
	s.ApplicationId = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) SetEstimatedApprovalDuration(v *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) *GetQuotaApplicationProgressInfoResponseBodyModule {
	s.EstimatedApprovalDuration = v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) SetPercent(v int32) *GetQuotaApplicationProgressInfoResponseBodyModule {
	s.Percent = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) SetReminderInfo(v *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) *GetQuotaApplicationProgressInfoResponseBodyModule {
	s.ReminderInfo = v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) SetStatus(v string) *GetQuotaApplicationProgressInfoResponseBodyModule {
	s.Status = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModule) Validate() error {
	if s.EstimatedApprovalDuration != nil {
		if err := s.EstimatedApprovalDuration.Validate(); err != nil {
			return err
		}
	}
	if s.ReminderInfo != nil {
		if err := s.ReminderInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration struct {
	// example:
	//
	// 3
	Duration *int32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// example:
	//
	// day
	Unit *string `json:"Unit,omitempty" xml:"Unit,omitempty"`
}

func (s GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) GetDuration() *int32 {
	return s.Duration
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) GetUnit() *string {
	return s.Unit
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) SetDuration(v int32) *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration {
	s.Duration = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) SetUnit(v string) *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration {
	s.Unit = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleEstimatedApprovalDuration) Validate() error {
	return dara.Validate(s)
}

type GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo struct {
	// example:
	//
	// false
	CanRemind *bool `json:"CanRemind,omitempty" xml:"CanRemind,omitempty"`
	// example:
	//
	// 2026-12-28T04:00:00Z
	NextRemindTime *string `json:"NextRemindTime,omitempty" xml:"NextRemindTime,omitempty"`
	// example:
	//
	// A reminder has recently been sent for this application.
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
}

func (s GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) String() string {
	return dara.Prettify(s)
}

func (s GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) GoString() string {
	return s.String()
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) GetCanRemind() *bool {
	return s.CanRemind
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) GetNextRemindTime() *string {
	return s.NextRemindTime
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) GetReason() *string {
	return s.Reason
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) SetCanRemind(v bool) *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo {
	s.CanRemind = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) SetNextRemindTime(v string) *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo {
	s.NextRemindTime = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) SetReason(v string) *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo {
	s.Reason = &v
	return s
}

func (s *GetQuotaApplicationProgressInfoResponseBodyModuleReminderInfo) Validate() error {
	return dara.Validate(s)
}
