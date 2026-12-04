// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSimilarJobInfosResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListSimilarJobInfosResponseBodyData) *ListSimilarJobInfosResponseBody
	GetData() *ListSimilarJobInfosResponseBodyData
	SetErrorCode(v string) *ListSimilarJobInfosResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *ListSimilarJobInfosResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *ListSimilarJobInfosResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *ListSimilarJobInfosResponseBody
	GetRequestId() *string
}

type ListSimilarJobInfosResponseBody struct {
	Data      *ListSimilarJobInfosResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	ErrorCode *string                              `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	ErrorMsg  *string                              `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	HttpCode  *int32                               `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	RequestId *string                              `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListSimilarJobInfosResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSimilarJobInfosResponseBody) GoString() string {
	return s.String()
}

func (s *ListSimilarJobInfosResponseBody) GetData() *ListSimilarJobInfosResponseBodyData {
	return s.Data
}

func (s *ListSimilarJobInfosResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListSimilarJobInfosResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *ListSimilarJobInfosResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *ListSimilarJobInfosResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSimilarJobInfosResponseBody) SetData(v *ListSimilarJobInfosResponseBodyData) *ListSimilarJobInfosResponseBody {
	s.Data = v
	return s
}

func (s *ListSimilarJobInfosResponseBody) SetErrorCode(v string) *ListSimilarJobInfosResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *ListSimilarJobInfosResponseBody) SetErrorMsg(v string) *ListSimilarJobInfosResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *ListSimilarJobInfosResponseBody) SetHttpCode(v int32) *ListSimilarJobInfosResponseBody {
	s.HttpCode = &v
	return s
}

func (s *ListSimilarJobInfosResponseBody) SetRequestId(v string) *ListSimilarJobInfosResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSimilarJobInfosResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSimilarJobInfosResponseBodyData struct {
	JobInfoList []*ListSimilarJobInfosResponseBodyDataJobInfoList `json:"jobInfoList,omitempty" xml:"jobInfoList,omitempty" type:"Repeated"`
	PageNumber  *int64                                            `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	PageSize    *int64                                            `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	TotalCount  *int64                                            `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListSimilarJobInfosResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSimilarJobInfosResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSimilarJobInfosResponseBodyData) GetJobInfoList() []*ListSimilarJobInfosResponseBodyDataJobInfoList {
	return s.JobInfoList
}

func (s *ListSimilarJobInfosResponseBodyData) GetPageNumber() *int64 {
	return s.PageNumber
}

func (s *ListSimilarJobInfosResponseBodyData) GetPageSize() *int64 {
	return s.PageSize
}

func (s *ListSimilarJobInfosResponseBodyData) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListSimilarJobInfosResponseBodyData) SetJobInfoList(v []*ListSimilarJobInfosResponseBodyDataJobInfoList) *ListSimilarJobInfosResponseBodyData {
	s.JobInfoList = v
	return s
}

func (s *ListSimilarJobInfosResponseBodyData) SetPageNumber(v int64) *ListSimilarJobInfosResponseBodyData {
	s.PageNumber = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyData) SetPageSize(v int64) *ListSimilarJobInfosResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyData) SetTotalCount(v int64) *ListSimilarJobInfosResponseBodyData {
	s.TotalCount = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyData) Validate() error {
	if s.JobInfoList != nil {
		for _, item := range s.JobInfoList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSimilarJobInfosResponseBodyDataJobInfoList struct {
	Cu              *float64 `json:"cu,omitempty" xml:"cu,omitempty"`
	CuUsage         *int64   `json:"cuUsage,omitempty" xml:"cuUsage,omitempty"`
	ExtNodeId       *string  `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	ExtNodeName     *string  `json:"extNodeName,omitempty" xml:"extNodeName,omitempty"`
	InputBytes      *float64 `json:"inputBytes,omitempty" xml:"inputBytes,omitempty"`
	InstanceId      *string  `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	JobOwner        *string  `json:"jobOwner,omitempty" xml:"jobOwner,omitempty"`
	JobType         *string  `json:"jobType,omitempty" xml:"jobType,omitempty"`
	MemoryUsage     *int64   `json:"memoryUsage,omitempty" xml:"memoryUsage,omitempty"`
	Priority        *int64   `json:"priority,omitempty" xml:"priority,omitempty"`
	Project         *string  `json:"project,omitempty" xml:"project,omitempty"`
	QuotaNickname   *string  `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	QuotaType       *string  `json:"quotaType,omitempty" xml:"quotaType,omitempty"`
	RunningTime     *int64   `json:"runningTime,omitempty" xml:"runningTime,omitempty"`
	Signature       *string  `json:"signature,omitempty" xml:"signature,omitempty"`
	Status          *string  `json:"status,omitempty" xml:"status,omitempty"`
	SubmittedAtTime *int64   `json:"submittedAtTime,omitempty" xml:"submittedAtTime,omitempty"`
	TaskName        *string  `json:"taskName,omitempty" xml:"taskName,omitempty"`
	WaitingTime     *int64   `json:"waitingTime,omitempty" xml:"waitingTime,omitempty"`
}

func (s ListSimilarJobInfosResponseBodyDataJobInfoList) String() string {
	return dara.Prettify(s)
}

func (s ListSimilarJobInfosResponseBodyDataJobInfoList) GoString() string {
	return s.String()
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetCu() *float64 {
	return s.Cu
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetCuUsage() *int64 {
	return s.CuUsage
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetExtNodeName() *string {
	return s.ExtNodeName
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetInputBytes() *float64 {
	return s.InputBytes
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetInstanceId() *string {
	return s.InstanceId
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetJobOwner() *string {
	return s.JobOwner
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetJobType() *string {
	return s.JobType
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetMemoryUsage() *int64 {
	return s.MemoryUsage
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetPriority() *int64 {
	return s.Priority
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetProject() *string {
	return s.Project
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetQuotaType() *string {
	return s.QuotaType
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetRunningTime() *int64 {
	return s.RunningTime
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetSignature() *string {
	return s.Signature
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetStatus() *string {
	return s.Status
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetSubmittedAtTime() *int64 {
	return s.SubmittedAtTime
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetTaskName() *string {
	return s.TaskName
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) GetWaitingTime() *int64 {
	return s.WaitingTime
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetCu(v float64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.Cu = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetCuUsage(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.CuUsage = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetExtNodeId(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.ExtNodeId = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetExtNodeName(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.ExtNodeName = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetInputBytes(v float64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.InputBytes = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetInstanceId(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.InstanceId = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetJobOwner(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.JobOwner = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetJobType(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.JobType = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetMemoryUsage(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.MemoryUsage = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetPriority(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.Priority = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetProject(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.Project = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetQuotaNickname(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.QuotaNickname = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetQuotaType(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.QuotaType = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetRunningTime(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.RunningTime = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetSignature(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.Signature = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetStatus(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.Status = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetSubmittedAtTime(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.SubmittedAtTime = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetTaskName(v string) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.TaskName = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) SetWaitingTime(v int64) *ListSimilarJobInfosResponseBodyDataJobInfoList {
	s.WaitingTime = &v
	return s
}

func (s *ListSimilarJobInfosResponseBodyDataJobInfoList) Validate() error {
	return dara.Validate(s)
}
