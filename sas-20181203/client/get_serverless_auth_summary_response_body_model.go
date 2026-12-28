// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetServerlessAuthSummaryResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetServerlessAuthSummaryResponseBodyData) *GetServerlessAuthSummaryResponseBody
	GetData() *GetServerlessAuthSummaryResponseBodyData
	SetRequestId(v string) *GetServerlessAuthSummaryResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetServerlessAuthSummaryResponseBody
	GetSuccess() *bool
}

type GetServerlessAuthSummaryResponseBody struct {
	// The returned data details.
	Data *GetServerlessAuthSummaryResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The ID of the request.
	//
	// example:
	//
	// F8B6F758-BCD4-597A-8A2C-DA5A552C****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API call was successful. Valid values:
	//
	// - **true**: Successful.
	//
	// - **false**: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetServerlessAuthSummaryResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetServerlessAuthSummaryResponseBody) GoString() string {
	return s.String()
}

func (s *GetServerlessAuthSummaryResponseBody) GetData() *GetServerlessAuthSummaryResponseBodyData {
	return s.Data
}

func (s *GetServerlessAuthSummaryResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetServerlessAuthSummaryResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetServerlessAuthSummaryResponseBody) SetData(v *GetServerlessAuthSummaryResponseBodyData) *GetServerlessAuthSummaryResponseBody {
	s.Data = v
	return s
}

func (s *GetServerlessAuthSummaryResponseBody) SetRequestId(v string) *GetServerlessAuthSummaryResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBody) SetSuccess(v bool) *GetServerlessAuthSummaryResponseBody {
	s.Success = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetServerlessAuthSummaryResponseBodyData struct {
	// Specifies whether automatic binding is enabled. Valid values:
	//
	// - **0**: Disabled.
	//
	// - **1**: Enabled.
	//
	// example:
	//
	// 1
	AutoBind *int32 `json:"AutoBind,omitempty" xml:"AutoBind,omitempty"`
	// Specifies whether pre-bound asset configurations exist. Pre-binding refers to the asset binding configurations selected in advance during purchase. Valid values:
	//
	// - **0**: Does not exist.
	//
	// - **1**: Exists.
	//
	// example:
	//
	// true
	HasPreBindSetting *bool `json:"HasPreBindSetting,omitempty" xml:"HasPreBindSetting,omitempty"`
	// Specifies whether the instance is a pay-as-you-go instance. Valid values:
	//
	// - **true**: Yes.
	//
	// - **false**: No.
	//
	// example:
	//
	// true
	IsPostPaid *bool `json:"IsPostPaid,omitempty" xml:"IsPostPaid,omitempty"`
	// The pay-as-you-go status of Serverless. Valid values:
	//
	// - **true**: Active.
	//
	// - **false**: Inactive.
	//
	// example:
	//
	// true
	IsServerlessPostPaidValid *bool `json:"IsServerlessPostPaidValid,omitempty" xml:"IsServerlessPostPaidValid,omitempty"`
	// The pay-as-you-go module switch. Valid values:
	//
	// - **VUL**: Vulnerability fixing module.
	//
	// - **CSPM**: Cloud Security Posture Management (CSPM) module.
	//
	// - **AGENTLESS**: Agentless detection module.
	//
	// - **SERVERLESS**: Serverless security module.
	//
	// - **CTDR**: Cloud Threat Detection and Response (CTDR) module.
	//
	// example:
	//
	// SERVERLESS
	PostPaidModuleSwitch *string `json:"PostPaidModuleSwitch,omitempty" xml:"PostPaidModuleSwitch,omitempty"`
	// The time when the pay-as-you-go billing method was activated. Unit: milliseconds.
	//
	// example:
	//
	// 1655432638000
	PostPaidOpenTime *int64 `json:"PostPaidOpenTime,omitempty" xml:"PostPaidOpenTime,omitempty"`
	// The pay-as-you-go instance status. Valid values:
	//
	// - **1**: Active.
	//
	// - **2**: Stopped due to overdue payment.
	//
	// example:
	//
	// 1
	PostPaidStatus *int32 `json:"PostPaidStatus,omitempty" xml:"PostPaidStatus,omitempty"`
	// The pay-as-you-go instance ID.
	//
	// example:
	//
	// sas-postpay-**
	PostpaidInstanceId *string `json:"PostpaidInstanceId,omitempty" xml:"PostpaidInstanceId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The total number of bound applications.
	//
	// example:
	//
	// 10
	TotalBindAppCount *int32 `json:"TotalBindAppCount,omitempty" xml:"TotalBindAppCount,omitempty"`
	// The total number of bound cores.
	//
	// example:
	//
	// 1
	TotalBindCoreCount *int32 `json:"TotalBindCoreCount,omitempty" xml:"TotalBindCoreCount,omitempty"`
	// The total number of bound instances.
	//
	// example:
	//
	// 1
	TotalBindInstanceCount *int32 `json:"TotalBindInstanceCount,omitempty" xml:"TotalBindInstanceCount,omitempty"`
	// The total number of unbound applications.
	//
	// example:
	//
	// 1
	TotalUnBindAppCount *int32 `json:"TotalUnBindAppCount,omitempty" xml:"TotalUnBindAppCount,omitempty"`
	// The total number of unbound cores.
	//
	// example:
	//
	// 1
	TotalUnBindCoreCount *int32 `json:"TotalUnBindCoreCount,omitempty" xml:"TotalUnBindCoreCount,omitempty"`
	// The total number of unbound instances.
	//
	// example:
	//
	// 2
	TotalUnBindInstanceCount *int32 `json:"TotalUnBindInstanceCount,omitempty" xml:"TotalUnBindInstanceCount,omitempty"`
}

func (s GetServerlessAuthSummaryResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetServerlessAuthSummaryResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetAutoBind() *int32 {
	return s.AutoBind
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetHasPreBindSetting() *bool {
	return s.HasPreBindSetting
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetIsPostPaid() *bool {
	return s.IsPostPaid
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetIsServerlessPostPaidValid() *bool {
	return s.IsServerlessPostPaidValid
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetPostPaidModuleSwitch() *string {
	return s.PostPaidModuleSwitch
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetPostPaidOpenTime() *int64 {
	return s.PostPaidOpenTime
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetPostPaidStatus() *int32 {
	return s.PostPaidStatus
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetPostpaidInstanceId() *string {
	return s.PostpaidInstanceId
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalBindAppCount() *int32 {
	return s.TotalBindAppCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalBindCoreCount() *int32 {
	return s.TotalBindCoreCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalBindInstanceCount() *int32 {
	return s.TotalBindInstanceCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalUnBindAppCount() *int32 {
	return s.TotalUnBindAppCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalUnBindCoreCount() *int32 {
	return s.TotalUnBindCoreCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) GetTotalUnBindInstanceCount() *int32 {
	return s.TotalUnBindInstanceCount
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetAutoBind(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.AutoBind = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetHasPreBindSetting(v bool) *GetServerlessAuthSummaryResponseBodyData {
	s.HasPreBindSetting = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetIsPostPaid(v bool) *GetServerlessAuthSummaryResponseBodyData {
	s.IsPostPaid = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetIsServerlessPostPaidValid(v bool) *GetServerlessAuthSummaryResponseBodyData {
	s.IsServerlessPostPaidValid = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetPostPaidModuleSwitch(v string) *GetServerlessAuthSummaryResponseBodyData {
	s.PostPaidModuleSwitch = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetPostPaidOpenTime(v int64) *GetServerlessAuthSummaryResponseBodyData {
	s.PostPaidOpenTime = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetPostPaidStatus(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.PostPaidStatus = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetPostpaidInstanceId(v string) *GetServerlessAuthSummaryResponseBodyData {
	s.PostpaidInstanceId = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetRegionId(v string) *GetServerlessAuthSummaryResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalBindAppCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalBindAppCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalBindCoreCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalBindCoreCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalBindInstanceCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalBindInstanceCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalUnBindAppCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalUnBindAppCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalUnBindCoreCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalUnBindCoreCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) SetTotalUnBindInstanceCount(v int32) *GetServerlessAuthSummaryResponseBodyData {
	s.TotalUnBindInstanceCount = &v
	return s
}

func (s *GetServerlessAuthSummaryResponseBodyData) Validate() error {
	return dara.Validate(s)
}
