// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetJobInfoResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetJobInfoResponseBodyData) *GetJobInfoResponseBody
	GetData() *GetJobInfoResponseBodyData
	SetErrorCode(v string) *GetJobInfoResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetJobInfoResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetJobInfoResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetJobInfoResponseBody
	GetRequestId() *string
}

type GetJobInfoResponseBody struct {
	// The response data.
	Data *GetJobInfoResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// OBJECT_NOT_EXIST
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// This object does not exist.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// - 1xx: Informational response. The request was received and is being processed.
	//
	// - 2xx: Success. The request was successfully received, understood, and accepted by the server.
	//
	// - 3xx: Redirection. The request was redirected and further action is required to complete it.
	//
	// - 4xx: Client error. The request contains invalid parameters or bad syntax, or the specific request conditions cannot be met.
	//
	// - 5xx: Server error. The server failed to fulfill the request for other reasons.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0be3e0bb16654558425251398e27a9
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetJobInfoResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetJobInfoResponseBody) GoString() string {
	return s.String()
}

func (s *GetJobInfoResponseBody) GetData() *GetJobInfoResponseBodyData {
	return s.Data
}

func (s *GetJobInfoResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetJobInfoResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetJobInfoResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetJobInfoResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetJobInfoResponseBody) SetData(v *GetJobInfoResponseBodyData) *GetJobInfoResponseBody {
	s.Data = v
	return s
}

func (s *GetJobInfoResponseBody) SetErrorCode(v string) *GetJobInfoResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetJobInfoResponseBody) SetErrorMsg(v string) *GetJobInfoResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetJobInfoResponseBody) SetHttpCode(v int32) *GetJobInfoResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetJobInfoResponseBody) SetRequestId(v string) *GetJobInfoResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetJobInfoResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetJobInfoResponseBodyData struct {
	// The compute unit (CU) hours consumed by the job. This value is available only for completed jobs.
	//
	// example:
	//
	// 10
	CuUsage *int64 `json:"cuUsage,omitempty" xml:"cuUsage,omitempty"`
	// The time when the job finished running. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1672112913
	EndAtTime *int64 `json:"endAtTime,omitempty" xml:"endAtTime,omitempty"`
	// The upstream node ID.
	//
	// example:
	//
	// node_4
	ExtNodeId *string `json:"extNodeId,omitempty" xml:"extNodeId,omitempty"`
	// The account ID of the task owner.
	//
	// example:
	//
	// duty_2
	ExtNodeOnDuty *string `json:"extNodeOnDuty,omitempty" xml:"extNodeOnDuty,omitempty"`
	// The upstream platform.
	//
	// example:
	//
	// platform_3
	ExtPlantFrom *string `json:"extPlantFrom,omitempty" xml:"extPlantFrom,omitempty"`
	// The amount of data scanned by the job.
	//
	// example:
	//
	// 1234
	InputBytes *float64 `json:"inputBytes,omitempty" xml:"inputBytes,omitempty"`
	// The job ID.
	//
	// example:
	//
	// 20230410****60gg
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The job owner.
	//
	// example:
	//
	// ALIYUN$7632***@aliyun.com
	JobOwner *string `json:"jobOwner,omitempty" xml:"jobOwner,omitempty"`
	// The list of sub-statuses in the job lifecycle.
	JobSubStatusList []*GetJobInfoResponseBodyDataJobSubStatusList `json:"jobSubStatusList,omitempty" xml:"jobSubStatusList,omitempty" type:"Repeated"`
	// The job type.
	//
	// example:
	//
	// SQL
	JobType *string `json:"jobType,omitempty" xml:"jobType,omitempty"`
	// The memory hours consumed by the job. This value is available only for completed jobs.
	//
	// example:
	//
	// 40
	MemoryUsage *int64 `json:"memoryUsage,omitempty" xml:"memoryUsage,omitempty"`
	// The job priority.
	//
	// example:
	//
	// 1
	Priority *int64 `json:"priority,omitempty" xml:"priority,omitempty"`
	// The project name.
	//
	// example:
	//
	// dp_cdm_prod
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The nickname of the compute quota used by the job.
	//
	// example:
	//
	// os_bigdata
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	// The quota type.
	//
	// example:
	//
	// subscription
	QuotaType *string `json:"quotaType,omitempty" xml:"quotaType,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The time when the job started running, specifically when it obtained the first compute resource. For jobs with a very short running time or those that do not consume compute resources, such as DDL statements, the job submission time is used instead.
	//
	// example:
	//
	// 1672112113
	RunningAtTime *int64 `json:"runningAtTime,omitempty" xml:"runningAtTime,omitempty"`
	// The running duration from job execution start to completion. Unit: seconds.
	//
	// example:
	//
	// 800
	RunningTime *int64 `json:"runningTime,omitempty" xml:"runningTime,omitempty"`
	// The intelligent diagnostics results.
	SceneResults []*GetJobInfoResponseBodyDataSceneResults `json:"sceneResults,omitempty" xml:"sceneResults,omitempty" type:"Repeated"`
	// The SQL job signature. You can use this signature to query the instances of each SQL execution.
	//
	// example:
	//
	// 20c1efb4a7caca1865f4aa784bb500efae74af04
	Signature *string `json:"signature,omitempty" xml:"signature,omitempty"`
	// The job status.
	//
	// example:
	//
	// running
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The time when the job was submitted. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1672112013
	SubmittedAtTime *int64 `json:"submittedAtTime,omitempty" xml:"submittedAtTime,omitempty"`
	// The tenant ID.
	//
	// example:
	//
	// 4784****5249
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
	// The total running duration from job submission to completion. Unit: seconds.
	//
	// example:
	//
	// 900
	TotalTime *int64 `json:"totalTime,omitempty" xml:"totalTime,omitempty"`
	// The waiting duration from job submission to execution start. Unit: seconds.
	//
	// example:
	//
	// 100
	WaitingTime *int64 `json:"waitingTime,omitempty" xml:"waitingTime,omitempty"`
}

func (s GetJobInfoResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetJobInfoResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetJobInfoResponseBodyData) GetCuUsage() *int64 {
	return s.CuUsage
}

func (s *GetJobInfoResponseBodyData) GetEndAtTime() *int64 {
	return s.EndAtTime
}

func (s *GetJobInfoResponseBodyData) GetExtNodeId() *string {
	return s.ExtNodeId
}

func (s *GetJobInfoResponseBodyData) GetExtNodeOnDuty() *string {
	return s.ExtNodeOnDuty
}

func (s *GetJobInfoResponseBodyData) GetExtPlantFrom() *string {
	return s.ExtPlantFrom
}

func (s *GetJobInfoResponseBodyData) GetInputBytes() *float64 {
	return s.InputBytes
}

func (s *GetJobInfoResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetJobInfoResponseBodyData) GetJobOwner() *string {
	return s.JobOwner
}

func (s *GetJobInfoResponseBodyData) GetJobSubStatusList() []*GetJobInfoResponseBodyDataJobSubStatusList {
	return s.JobSubStatusList
}

func (s *GetJobInfoResponseBodyData) GetJobType() *string {
	return s.JobType
}

func (s *GetJobInfoResponseBodyData) GetMemoryUsage() *int64 {
	return s.MemoryUsage
}

func (s *GetJobInfoResponseBodyData) GetPriority() *int64 {
	return s.Priority
}

func (s *GetJobInfoResponseBodyData) GetProject() *string {
	return s.Project
}

func (s *GetJobInfoResponseBodyData) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *GetJobInfoResponseBodyData) GetQuotaType() *string {
	return s.QuotaType
}

func (s *GetJobInfoResponseBodyData) GetRegion() *string {
	return s.Region
}

func (s *GetJobInfoResponseBodyData) GetRunningAtTime() *int64 {
	return s.RunningAtTime
}

func (s *GetJobInfoResponseBodyData) GetRunningTime() *int64 {
	return s.RunningTime
}

func (s *GetJobInfoResponseBodyData) GetSceneResults() []*GetJobInfoResponseBodyDataSceneResults {
	return s.SceneResults
}

func (s *GetJobInfoResponseBodyData) GetSignature() *string {
	return s.Signature
}

func (s *GetJobInfoResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetJobInfoResponseBodyData) GetSubmittedAtTime() *int64 {
	return s.SubmittedAtTime
}

func (s *GetJobInfoResponseBodyData) GetTenantId() *string {
	return s.TenantId
}

func (s *GetJobInfoResponseBodyData) GetTotalTime() *int64 {
	return s.TotalTime
}

func (s *GetJobInfoResponseBodyData) GetWaitingTime() *int64 {
	return s.WaitingTime
}

func (s *GetJobInfoResponseBodyData) SetCuUsage(v int64) *GetJobInfoResponseBodyData {
	s.CuUsage = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetEndAtTime(v int64) *GetJobInfoResponseBodyData {
	s.EndAtTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetExtNodeId(v string) *GetJobInfoResponseBodyData {
	s.ExtNodeId = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetExtNodeOnDuty(v string) *GetJobInfoResponseBodyData {
	s.ExtNodeOnDuty = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetExtPlantFrom(v string) *GetJobInfoResponseBodyData {
	s.ExtPlantFrom = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetInputBytes(v float64) *GetJobInfoResponseBodyData {
	s.InputBytes = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetInstanceId(v string) *GetJobInfoResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetJobOwner(v string) *GetJobInfoResponseBodyData {
	s.JobOwner = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetJobSubStatusList(v []*GetJobInfoResponseBodyDataJobSubStatusList) *GetJobInfoResponseBodyData {
	s.JobSubStatusList = v
	return s
}

func (s *GetJobInfoResponseBodyData) SetJobType(v string) *GetJobInfoResponseBodyData {
	s.JobType = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetMemoryUsage(v int64) *GetJobInfoResponseBodyData {
	s.MemoryUsage = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetPriority(v int64) *GetJobInfoResponseBodyData {
	s.Priority = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetProject(v string) *GetJobInfoResponseBodyData {
	s.Project = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetQuotaNickname(v string) *GetJobInfoResponseBodyData {
	s.QuotaNickname = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetQuotaType(v string) *GetJobInfoResponseBodyData {
	s.QuotaType = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetRegion(v string) *GetJobInfoResponseBodyData {
	s.Region = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetRunningAtTime(v int64) *GetJobInfoResponseBodyData {
	s.RunningAtTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetRunningTime(v int64) *GetJobInfoResponseBodyData {
	s.RunningTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetSceneResults(v []*GetJobInfoResponseBodyDataSceneResults) *GetJobInfoResponseBodyData {
	s.SceneResults = v
	return s
}

func (s *GetJobInfoResponseBodyData) SetSignature(v string) *GetJobInfoResponseBodyData {
	s.Signature = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetStatus(v string) *GetJobInfoResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetSubmittedAtTime(v int64) *GetJobInfoResponseBodyData {
	s.SubmittedAtTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetTenantId(v string) *GetJobInfoResponseBodyData {
	s.TenantId = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetTotalTime(v int64) *GetJobInfoResponseBodyData {
	s.TotalTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) SetWaitingTime(v int64) *GetJobInfoResponseBodyData {
	s.WaitingTime = &v
	return s
}

func (s *GetJobInfoResponseBodyData) Validate() error {
	if s.JobSubStatusList != nil {
		for _, item := range s.JobSubStatusList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.SceneResults != nil {
		for _, item := range s.SceneResults {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetJobInfoResponseBodyDataJobSubStatusList struct {
	// The code of the sub-status.
	//
	// example:
	//
	// 1010
	Code *int32 `json:"code,omitempty" xml:"code,omitempty"`
	// The description of the sub-status.
	//
	// example:
	//
	// Waiting for scheduling
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The start time of the sub-status. The time is displayed in years, months, days, hours, minutes, and seconds, including six decimal places for seconds and a numeric time zone offset relative to UTC, such as +0800.
	//
	// example:
	//
	// 2025-03-05 00:04:15.717364 +0800
	StartTime *string `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s GetJobInfoResponseBodyDataJobSubStatusList) String() string {
	return dara.Prettify(s)
}

func (s GetJobInfoResponseBodyDataJobSubStatusList) GoString() string {
	return s.String()
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) GetCode() *int32 {
	return s.Code
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) GetDescription() *string {
	return s.Description
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) GetStartTime() *string {
	return s.StartTime
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) SetCode(v int32) *GetJobInfoResponseBodyDataJobSubStatusList {
	s.Code = &v
	return s
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) SetDescription(v string) *GetJobInfoResponseBodyDataJobSubStatusList {
	s.Description = &v
	return s
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) SetStartTime(v string) *GetJobInfoResponseBodyDataJobSubStatusList {
	s.StartTime = &v
	return s
}

func (s *GetJobInfoResponseBodyDataJobSubStatusList) Validate() error {
	return dara.Validate(s)
}

type GetJobInfoResponseBodyDataSceneResults struct {
	// The details of the intelligent diagnostics result.
	//
	// example:
	//
	// This job uses annual and monthly computing resources. It may be that the job is waiting for resources due to the large amount of overall job running data, many resources requested, and low job priority. Please go to Resource Consumption to view the specific situation. You can also go to Cost Optimization to see if you need to adjust resource configuration.
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The node information for data skew and data bloat. This parameter is returned only when the diagnostics scenario is data skew or data bloat.
	//
	// example:
	//
	// {"jobinsight_data_skew_node":"M8_6_7"}
	Params map[string]*string `json:"params,omitempty" xml:"params,omitempty"`
	// The scenario of the intelligent diagnostics result.
	//
	// example:
	//
	// LackResource
	Scene *string `json:"scene,omitempty" xml:"scene,omitempty"`
	// The tag of the intelligent diagnostics result.
	//
	// example:
	//
	// SubscriptionLackResource
	SceneTag *string `json:"sceneTag,omitempty" xml:"sceneTag,omitempty"`
	// The brief description of the intelligent diagnostics result.
	//
	// example:
	//
	// Insufficient computing resources available for the job. Click to view details.
	Summary *string `json:"summary,omitempty" xml:"summary,omitempty"`
	// The type of the intelligent diagnostics result.
	//
	// example:
	//
	// warning
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetJobInfoResponseBodyDataSceneResults) String() string {
	return dara.Prettify(s)
}

func (s GetJobInfoResponseBodyDataSceneResults) GoString() string {
	return s.String()
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetDescription() *string {
	return s.Description
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetParams() map[string]*string {
	return s.Params
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetScene() *string {
	return s.Scene
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetSceneTag() *string {
	return s.SceneTag
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetSummary() *string {
	return s.Summary
}

func (s *GetJobInfoResponseBodyDataSceneResults) GetType() *string {
	return s.Type
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetDescription(v string) *GetJobInfoResponseBodyDataSceneResults {
	s.Description = &v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetParams(v map[string]*string) *GetJobInfoResponseBodyDataSceneResults {
	s.Params = v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetScene(v string) *GetJobInfoResponseBodyDataSceneResults {
	s.Scene = &v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetSceneTag(v string) *GetJobInfoResponseBodyDataSceneResults {
	s.SceneTag = &v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetSummary(v string) *GetJobInfoResponseBodyDataSceneResults {
	s.Summary = &v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) SetType(v string) *GetJobInfoResponseBodyDataSceneResults {
	s.Type = &v
	return s
}

func (s *GetJobInfoResponseBodyDataSceneResults) Validate() error {
	return dara.Validate(s)
}
