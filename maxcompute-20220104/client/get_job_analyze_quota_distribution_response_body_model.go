// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobAnalyzeQuotaDistributionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetJobAnalyzeQuotaDistributionResponseBodyData) *GetJobAnalyzeQuotaDistributionResponseBody
	GetData() *GetJobAnalyzeQuotaDistributionResponseBodyData
	SetErrorCode(v string) *GetJobAnalyzeQuotaDistributionResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetJobAnalyzeQuotaDistributionResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetJobAnalyzeQuotaDistributionResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobAnalyzeQuotaDistributionResponseBody
	GetRequestId() *string
}

type GetJobAnalyzeQuotaDistributionResponseBody struct {
	Data      *GetJobAnalyzeQuotaDistributionResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                                         `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                                         `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                                          `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                                         `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) GetData() *GetJobAnalyzeQuotaDistributionResponseBodyData {
	return s.Data
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) SetData(v *GetJobAnalyzeQuotaDistributionResponseBodyData) *GetJobAnalyzeQuotaDistributionResponseBody {
	s.Data = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) SetErrorCode(v string) *GetJobAnalyzeQuotaDistributionResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) SetErrorMsg(v string) *GetJobAnalyzeQuotaDistributionResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) SetHttpCode(v int32) *GetJobAnalyzeQuotaDistributionResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) SetRequestId(v string) *GetJobAnalyzeQuotaDistributionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobAnalyzeQuotaDistributionResponseBodyData struct {
	CurrentTime   *int64                                                 `json:"currentTime,omitempty" xml:"currentTime,omitempty"`
	QuotaNickname *string                                                `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	Running       *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning `json:"running,omitempty" xml:"running,omitempty" type:"Struct"`
	Waiting       *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting `json:"waiting,omitempty" xml:"waiting,omitempty" type:"Struct"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) GetCurrentTime() *int64 {
	return s.CurrentTime
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) GetRunning() *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning {
	return s.Running
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) GetWaiting() *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting {
	return s.Waiting
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) SetCurrentTime(v int64) *GetJobAnalyzeQuotaDistributionResponseBodyData {
	s.CurrentTime = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) SetQuotaNickname(v string) *GetJobAnalyzeQuotaDistributionResponseBodyData {
	s.QuotaNickname = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) SetRunning(v *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) *GetJobAnalyzeQuotaDistributionResponseBodyData {
	s.Running = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) SetWaiting(v *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) *GetJobAnalyzeQuotaDistributionResponseBodyData {
	s.Waiting = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyData) Validate() error {
	if s.Running != nil {
		if err := s.Running.Validate(); err != nil {
			return err
		}
	}
	if s.Waiting != nil {
		if err := s.Waiting.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataRunning struct {
	CurrentJob    *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob     `json:"currentJob,omitempty" xml:"currentJob,omitempty" type:"Struct"`
	Distribution  []*GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution `json:"distribution,omitempty" xml:"distribution,omitempty" type:"Repeated"`
	TotalCu       *int32                                                               `json:"totalCu,omitempty" xml:"totalCu,omitempty"`
	TotalJobCount *int32                                                               `json:"totalJobCount,omitempty" xml:"totalJobCount,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) GetCurrentJob() *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob {
	return s.CurrentJob
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) GetDistribution() []*GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution {
	return s.Distribution
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) GetTotalCu() *int32 {
	return s.TotalCu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) GetTotalJobCount() *int32 {
	return s.TotalJobCount
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) SetCurrentJob(v *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning {
	s.CurrentJob = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) SetDistribution(v []*GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning {
	s.Distribution = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) SetTotalCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning {
	s.TotalCu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) SetTotalJobCount(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning {
	s.TotalJobCount = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunning) Validate() error {
	if s.CurrentJob != nil {
		if err := s.CurrentJob.Validate(); err != nil {
			return err
		}
	}
	if s.Distribution != nil {
		for _, item := range s.Distribution {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob struct {
	Cu         *int32   `json:"cu,omitempty" xml:"cu,omitempty"`
	InstanceId *string  `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	Percent    *float64 `json:"percent,omitempty" xml:"percent,omitempty"`
	Priority   *int32   `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) GetCu() *int32 {
	return s.Cu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) GetPercent() *float64 {
	return s.Percent
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) GetPriority() *int32 {
	return s.Priority
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) SetCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob {
	s.Cu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) SetInstanceId(v string) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob {
	s.InstanceId = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) SetPercent(v float64) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob {
	s.Percent = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) SetPriority(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob {
	s.Priority = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningCurrentJob) Validate() error {
	return dara.Validate(s)
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution struct {
	Cu       *int32   `json:"cu,omitempty" xml:"cu,omitempty"`
	JobCount *int32   `json:"jobCount,omitempty" xml:"jobCount,omitempty"`
	Percent  *float64 `json:"percent,omitempty" xml:"percent,omitempty"`
	Priority *int32   `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) GetCu() *int32 {
	return s.Cu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) GetJobCount() *int32 {
	return s.JobCount
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) GetPercent() *float64 {
	return s.Percent
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) GetPriority() *int32 {
	return s.Priority
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) SetCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution {
	s.Cu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) SetJobCount(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution {
	s.JobCount = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) SetPercent(v float64) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution {
	s.Percent = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) SetPriority(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution {
	s.Priority = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataRunningDistribution) Validate() error {
	return dara.Validate(s)
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting struct {
	CurrentJob    *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob     `json:"currentJob,omitempty" xml:"currentJob,omitempty" type:"Struct"`
	Distribution  []*GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution `json:"distribution,omitempty" xml:"distribution,omitempty" type:"Repeated"`
	TotalCu       *int32                                                               `json:"totalCu,omitempty" xml:"totalCu,omitempty"`
	TotalJobCount *int32                                                               `json:"totalJobCount,omitempty" xml:"totalJobCount,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) GetCurrentJob() *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob {
	return s.CurrentJob
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) GetDistribution() []*GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution {
	return s.Distribution
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) GetTotalCu() *int32 {
	return s.TotalCu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) GetTotalJobCount() *int32 {
	return s.TotalJobCount
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) SetCurrentJob(v *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting {
	s.CurrentJob = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) SetDistribution(v []*GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting {
	s.Distribution = v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) SetTotalCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting {
	s.TotalCu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) SetTotalJobCount(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting {
	s.TotalJobCount = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaiting) Validate() error {
	if s.CurrentJob != nil {
		if err := s.CurrentJob.Validate(); err != nil {
			return err
		}
	}
	if s.Distribution != nil {
		for _, item := range s.Distribution {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob struct {
	Cu         *int32   `json:"cu,omitempty" xml:"cu,omitempty"`
	InstanceId *string  `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	Percent    *float64 `json:"percent,omitempty" xml:"percent,omitempty"`
	Priority   *int32   `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) GetCu() *int32 {
	return s.Cu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) GetPercent() *float64 {
	return s.Percent
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) GetPriority() *int32 {
	return s.Priority
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) SetCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob {
	s.Cu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) SetInstanceId(v string) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob {
	s.InstanceId = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) SetPercent(v float64) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob {
	s.Percent = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) SetPriority(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob {
	s.Priority = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingCurrentJob) Validate() error {
	return dara.Validate(s)
}

type GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution struct {
	Cu       *int32   `json:"cu,omitempty" xml:"cu,omitempty"`
	JobCount *int32   `json:"jobCount,omitempty" xml:"jobCount,omitempty"`
	Percent  *float64 `json:"percent,omitempty" xml:"percent,omitempty"`
	Priority *int32   `json:"priority,omitempty" xml:"priority,omitempty"`
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) String() string {
	return dara.Prettify(s)
}

func (s GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) GoString() string {
	return s.String()
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) GetCu() *int32 {
	return s.Cu
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) GetJobCount() *int32 {
	return s.JobCount
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) GetPercent() *float64 {
	return s.Percent
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) GetPriority() *int32 {
	return s.Priority
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) SetCu(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution {
	s.Cu = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) SetJobCount(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution {
	s.JobCount = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) SetPercent(v float64) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution {
	s.Percent = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) SetPriority(v int32) *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution {
	s.Priority = &v
	return s
}

func (s *GetJobAnalyzeQuotaDistributionResponseBodyDataWaitingDistribution) Validate() error {
	return dara.Validate(s)
}
