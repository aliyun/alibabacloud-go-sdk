// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPipelinesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPipelinesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListPipelinesResponseBody
	GetNextToken() *string
	SetPipelines(v []*ListPipelinesResponseBodyPipelines) *ListPipelinesResponseBody
	GetPipelines() []*ListPipelinesResponseBodyPipelines
	SetRequestId(v string) *ListPipelinesResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListPipelinesResponseBody
	GetTotalCount() *int32
}

type ListPipelinesResponseBody struct {
	// The maximum number of entries per page passed in the request. This value is echoed back.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page. An empty string indicates that the last page is reached.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of pipelines.
	//
	// example:
	//
	// [{"pipelineName":"my-pipeline","regionId":"cn-hangzhou","scheduleType":"RunOnce","scheduleStatus":"None"}]
	Pipelines []*ListPipelinesResponseBodyPipelines `json:"pipelines,omitempty" xml:"pipelines,omitempty" type:"Repeated"`
	// The request ID, which is used to locate the request when troubleshooting issues.
	//
	// example:
	//
	// 9ACFB10A-1B2C-3D4E-5F6G-7H8I9J0K1L2M
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of pipelines that meet the filter conditions.
	//
	// example:
	//
	// 100
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListPipelinesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBody) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPipelinesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPipelinesResponseBody) GetPipelines() []*ListPipelinesResponseBodyPipelines {
	return s.Pipelines
}

func (s *ListPipelinesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPipelinesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListPipelinesResponseBody) SetMaxResults(v int32) *ListPipelinesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListPipelinesResponseBody) SetNextToken(v string) *ListPipelinesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListPipelinesResponseBody) SetPipelines(v []*ListPipelinesResponseBodyPipelines) *ListPipelinesResponseBody {
	s.Pipelines = v
	return s
}

func (s *ListPipelinesResponseBody) SetRequestId(v string) *ListPipelinesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPipelinesResponseBody) SetTotalCount(v int32) *ListPipelinesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListPipelinesResponseBody) Validate() error {
	if s.Pipelines != nil {
		for _, item := range s.Pipelines {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelines struct {
	// The timestamp of the committed watermark.
	//
	// example:
	//
	// 1767225600
	CommittedWatermark *int64 `json:"committedWatermark,omitempty" xml:"committedWatermark,omitempty"`
	// The time when the pipeline was created. The time is in the ISO 8601 standard in UTC.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2026-01-01T00:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the pipeline.
	//
	// example:
	//
	// My pipeline
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The execution policy.
	//
	// example:
	//
	// {"mode":"RunOnce","runOnce":{"fromTime":1735660800000,"toTime":1735747200000}}
	ExecutePolicy *ListPipelinesResponseBodyPipelinesExecutePolicy `json:"executePolicy,omitempty" xml:"executePolicy,omitempty" type:"Struct"`
	// The ID of the last run.
	//
	// example:
	//
	// run-20260101-0001
	LastRunId *string `json:"lastRunId,omitempty" xml:"lastRunId,omitempty"`
	// The status of the last run.
	//
	// example:
	//
	// Running
	LastRunStatus *string `json:"lastRunStatus,omitempty" xml:"lastRunStatus,omitempty"`
	// The timestamp of the next scheduled trigger.
	//
	// example:
	//
	// 1767229200
	NextTriggerTime *int64 `json:"nextTriggerTime,omitempty" xml:"nextTriggerTime,omitempty"`
	// The reason for the schedule pause.
	//
	// example:
	//
	// manual
	PausedReason *string `json:"pausedReason,omitempty" xml:"pausedReason,omitempty"`
	// The orchestration configuration of the pipeline.
	Pipeline *ListPipelinesResponseBodyPipelinesPipeline `json:"pipeline,omitempty" xml:"pipeline,omitempty" type:"Struct"`
	// The type of the pipeline.
	//
	// example:
	//
	// ORCHESTRATION
	PipelineKind *string `json:"pipelineKind,omitempty" xml:"pipelineKind,omitempty"`
	// The name of the pipeline.
	//
	// example:
	//
	// my-pipeline
	PipelineName *string `json:"pipelineName,omitempty" xml:"pipelineName,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The schedule status. Valid values: None for no scheduling in RunOnce pipelines, Active, Paused, and Terminated.
	//
	// example:
	//
	// None
	ScheduleStatus *string `json:"scheduleStatus,omitempty" xml:"scheduleStatus,omitempty"`
	// The schedule type. Valid values: RunOnce for one-time execution, and Scheduled for periodic scheduling.
	//
	// example:
	//
	// RunOnce
	ScheduleType *string `json:"scheduleType,omitempty" xml:"scheduleType,omitempty"`
	// The pipeline sink, which is the destination for data writing.
	Sink *ListPipelinesResponseBodyPipelinesSink `json:"sink,omitempty" xml:"sink,omitempty" type:"Struct"`
	// The data source of the pipeline.
	//
	// example:
	//
	// {"type":"logstore","logstore":{"project":"my-sls-project","logstore":"agent-logs"},"inputFields":[{"name":"question","type":"text"}]}
	Source *ListPipelinesResponseBodyPipelinesSource `json:"source,omitempty" xml:"source,omitempty" type:"Struct"`
	// The time when the pipeline was last updated. The time is in the ISO 8601 standard in UTC.
	//
	// Use the UTC time format: yyyy-MM-ddTHH:mm:ssZ
	//
	// example:
	//
	// 2026-01-02T00:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
	// The version number of the pipeline configuration.
	//
	// example:
	//
	// 1
	Version *int32 `json:"version,omitempty" xml:"version,omitempty"`
	// The workspace associated with the pipeline.
	//
	// example:
	//
	// my-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListPipelinesResponseBodyPipelines) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelines) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelines) GetCommittedWatermark() *int64 {
	return s.CommittedWatermark
}

func (s *ListPipelinesResponseBodyPipelines) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListPipelinesResponseBodyPipelines) GetDescription() *string {
	return s.Description
}

func (s *ListPipelinesResponseBodyPipelines) GetExecutePolicy() *ListPipelinesResponseBodyPipelinesExecutePolicy {
	return s.ExecutePolicy
}

func (s *ListPipelinesResponseBodyPipelines) GetLastRunId() *string {
	return s.LastRunId
}

func (s *ListPipelinesResponseBodyPipelines) GetLastRunStatus() *string {
	return s.LastRunStatus
}

func (s *ListPipelinesResponseBodyPipelines) GetNextTriggerTime() *int64 {
	return s.NextTriggerTime
}

func (s *ListPipelinesResponseBodyPipelines) GetPausedReason() *string {
	return s.PausedReason
}

func (s *ListPipelinesResponseBodyPipelines) GetPipeline() *ListPipelinesResponseBodyPipelinesPipeline {
	return s.Pipeline
}

func (s *ListPipelinesResponseBodyPipelines) GetPipelineKind() *string {
	return s.PipelineKind
}

func (s *ListPipelinesResponseBodyPipelines) GetPipelineName() *string {
	return s.PipelineName
}

func (s *ListPipelinesResponseBodyPipelines) GetRegionId() *string {
	return s.RegionId
}

func (s *ListPipelinesResponseBodyPipelines) GetScheduleStatus() *string {
	return s.ScheduleStatus
}

func (s *ListPipelinesResponseBodyPipelines) GetScheduleType() *string {
	return s.ScheduleType
}

func (s *ListPipelinesResponseBodyPipelines) GetSink() *ListPipelinesResponseBodyPipelinesSink {
	return s.Sink
}

func (s *ListPipelinesResponseBodyPipelines) GetSource() *ListPipelinesResponseBodyPipelinesSource {
	return s.Source
}

func (s *ListPipelinesResponseBodyPipelines) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListPipelinesResponseBodyPipelines) GetVersion() *int32 {
	return s.Version
}

func (s *ListPipelinesResponseBodyPipelines) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListPipelinesResponseBodyPipelines) SetCommittedWatermark(v int64) *ListPipelinesResponseBodyPipelines {
	s.CommittedWatermark = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetCreateTime(v string) *ListPipelinesResponseBodyPipelines {
	s.CreateTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetDescription(v string) *ListPipelinesResponseBodyPipelines {
	s.Description = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetExecutePolicy(v *ListPipelinesResponseBodyPipelinesExecutePolicy) *ListPipelinesResponseBodyPipelines {
	s.ExecutePolicy = v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetLastRunId(v string) *ListPipelinesResponseBodyPipelines {
	s.LastRunId = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetLastRunStatus(v string) *ListPipelinesResponseBodyPipelines {
	s.LastRunStatus = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetNextTriggerTime(v int64) *ListPipelinesResponseBodyPipelines {
	s.NextTriggerTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetPausedReason(v string) *ListPipelinesResponseBodyPipelines {
	s.PausedReason = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetPipeline(v *ListPipelinesResponseBodyPipelinesPipeline) *ListPipelinesResponseBodyPipelines {
	s.Pipeline = v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetPipelineKind(v string) *ListPipelinesResponseBodyPipelines {
	s.PipelineKind = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetPipelineName(v string) *ListPipelinesResponseBodyPipelines {
	s.PipelineName = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetRegionId(v string) *ListPipelinesResponseBodyPipelines {
	s.RegionId = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetScheduleStatus(v string) *ListPipelinesResponseBodyPipelines {
	s.ScheduleStatus = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetScheduleType(v string) *ListPipelinesResponseBodyPipelines {
	s.ScheduleType = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetSink(v *ListPipelinesResponseBodyPipelinesSink) *ListPipelinesResponseBodyPipelines {
	s.Sink = v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetSource(v *ListPipelinesResponseBodyPipelinesSource) *ListPipelinesResponseBodyPipelines {
	s.Source = v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetUpdateTime(v string) *ListPipelinesResponseBodyPipelines {
	s.UpdateTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetVersion(v int32) *ListPipelinesResponseBodyPipelines {
	s.Version = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) SetWorkspace(v string) *ListPipelinesResponseBodyPipelines {
	s.Workspace = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelines) Validate() error {
	if s.ExecutePolicy != nil {
		if err := s.ExecutePolicy.Validate(); err != nil {
			return err
		}
	}
	if s.Pipeline != nil {
		if err := s.Pipeline.Validate(); err != nil {
			return err
		}
	}
	if s.Sink != nil {
		if err := s.Sink.Validate(); err != nil {
			return err
		}
	}
	if s.Source != nil {
		if err := s.Source.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesExecutePolicy struct {
	// The continuous execution configuration. This configuration is used when type is set to trace. The processing frequency is a fixed value managed by the server.
	//
	// example:
	//
	// {"fromTime":1735660800}
	Continuous *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous `json:"continuous,omitempty" xml:"continuous,omitempty" type:"Struct"`
	// The scheduling mode. RunOnce indicates one-time execution, and Scheduled indicates periodic scheduling.
	//
	// example:
	//
	// RunOnce
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The parameters for one-time execution. This parameter has a value only when mode is set to RunOnce.
	//
	// example:
	//
	// {"fromTime":1735660800000,"toTime":1735747200000}
	RunOnce *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce `json:"runOnce,omitempty" xml:"runOnce,omitempty" type:"Struct"`
	// The parameters for periodic scheduling. This parameter has a value only when mode is set to Scheduled.
	//
	// example:
	//
	// {"fromTime":1735660800000,"interval":"1h"}
	Scheduled *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled `json:"scheduled,omitempty" xml:"scheduled,omitempty" type:"Struct"`
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicy) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicy) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) GetContinuous() *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous {
	return s.Continuous
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) GetMode() *string {
	return s.Mode
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) GetRunOnce() *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce {
	return s.RunOnce
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) GetScheduled() *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled {
	return s.Scheduled
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) SetContinuous(v *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) *ListPipelinesResponseBodyPipelinesExecutePolicy {
	s.Continuous = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) SetMode(v string) *ListPipelinesResponseBodyPipelinesExecutePolicy {
	s.Mode = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) SetRunOnce(v *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) *ListPipelinesResponseBodyPipelinesExecutePolicy {
	s.RunOnce = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) SetScheduled(v *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) *ListPipelinesResponseBodyPipelinesExecutePolicy {
	s.Scheduled = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicy) Validate() error {
	if s.Continuous != nil {
		if err := s.Continuous.Validate(); err != nil {
			return err
		}
	}
	if s.RunOnce != nil {
		if err := s.RunOnce.Validate(); err != nil {
			return err
		}
	}
	if s.Scheduled != nil {
		if err := s.Scheduled.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesExecutePolicyContinuous struct {
	// The bootstrap start time. The value is a UNIX timestamp in seconds, which has the same precision as runOnce/scheduled.fromTime. Millisecond values greater than or equal to 1e12 are automatically converted. The cursor starts from this time aligned to the grid and catches up window by window. After catching up, it switches to minute intervals. By default, it starts from the current time and processes only incremental data.
	//
	// example:
	//
	// 1735660800
	FromTime *int64 `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) GetFromTime() *int64 {
	return s.FromTime
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) SetFromTime(v int64) *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous {
	s.FromTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyContinuous) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce struct {
	// The start time of the time slice. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735660800000
	FromTime *int64 `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
	// The end time of the time slice. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735747200000
	ToTime *int64 `json:"toTime,omitempty" xml:"toTime,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) GetFromTime() *int64 {
	return s.FromTime
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) GetToTime() *int64 {
	return s.ToTime
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) SetFromTime(v int64) *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce {
	s.FromTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) SetToTime(v int64) *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce {
	s.ToTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyRunOnce) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesExecutePolicyScheduled struct {
	// The data timestamp range each time you execute. The format is [start,end), which includes the start time but excludes the end time. The calculation is based on the scheduled time to execute from left to right. ±integer s/m/h/d indicates an offset, @s/m/h/d indicates rounding down, and 0s indicates the base time. The time is calculated in the UTC+8 time zone. For example, [-1d@d+12h,-1d@d+18h) indicates 12:00 to 18:00 on the previous day. This parameter applies only to Logstore time query epoch nodes. It cannot be enabled at the same time as border extension, and the end time cannot be later than the time to execute.
	//
	// example:
	//
	// [-1d@d+12h,-1d@d+18h)
	DataWindow *string `json:"dataWindow,omitempty" xml:"dataWindow,omitempty"`
	// The start time of the scheduling. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1735660800000
	FromTime *int64 `json:"fromTime,omitempty" xml:"fromTime,omitempty"`
	// The scheduling interval, such as 1h or 30m.
	//
	// example:
	//
	// 1h
	Interval *string `json:"interval,omitempty" xml:"interval,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) GetDataWindow() *string {
	return s.DataWindow
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) GetFromTime() *int64 {
	return s.FromTime
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) GetInterval() *string {
	return s.Interval
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) SetDataWindow(v string) *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled {
	s.DataWindow = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) SetFromTime(v int64) *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled {
	s.FromTime = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) SetInterval(v string) *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled {
	s.Interval = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesExecutePolicyScheduled) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesPipeline struct {
	// The list of orchestration nodes.
	Nodes []*ListPipelinesResponseBodyPipelinesPipelineNodes `json:"nodes,omitempty" xml:"nodes,omitempty" type:"Repeated"`
}

func (s ListPipelinesResponseBodyPipelinesPipeline) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesPipeline) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesPipeline) GetNodes() []*ListPipelinesResponseBodyPipelinesPipelineNodes {
	return s.Nodes
}

func (s *ListPipelinesResponseBodyPipelinesPipeline) SetNodes(v []*ListPipelinesResponseBodyPipelinesPipelineNodes) *ListPipelinesResponseBodyPipelinesPipeline {
	s.Nodes = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesPipeline) Validate() error {
	if s.Nodes != nil {
		for _, item := range s.Nodes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesPipelineNodes struct {
	// The node ID.
	//
	// example:
	//
	// stage_1
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The node parameters. The parameters use a key-value structure and vary based on the node type.
	//
	// example:
	//
	// {"stageId":"stage_1"}
	Parameters map[string]interface{} `json:"parameters,omitempty" xml:"parameters,omitempty"`
	// The node type.
	//
	// example:
	//
	// annotation-stage
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesPipelineNodes) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesPipelineNodes) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) GetId() *string {
	return s.Id
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) SetId(v string) *ListPipelinesResponseBodyPipelinesPipelineNodes {
	s.Id = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) SetParameters(v map[string]interface{}) *ListPipelinesResponseBodyPipelinesPipelineNodes {
	s.Parameters = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) SetType(v string) *ListPipelinesResponseBodyPipelinesPipelineNodes {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesPipelineNodes) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSink struct {
	// The conditional routing configuration. This parameter is used only when the sink type is condition.
	Condition *ListPipelinesResponseBodyPipelinesSinkCondition `json:"condition,omitempty" xml:"condition,omitempty" type:"Struct"`
	// The destination dataset configuration for the dataset sink. This parameter is used only when the sink type is dataset.
	Dataset *ListPipelinesResponseBodyPipelinesSinkDataset `json:"dataset,omitempty" xml:"dataset,omitempty" type:"Struct"`
	// The sink type. Valid values: dataset and condition.
	//
	// example:
	//
	// condition
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSink) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSink) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSink) GetCondition() *ListPipelinesResponseBodyPipelinesSinkCondition {
	return s.Condition
}

func (s *ListPipelinesResponseBodyPipelinesSink) GetDataset() *ListPipelinesResponseBodyPipelinesSinkDataset {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSink) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesSink) SetCondition(v *ListPipelinesResponseBodyPipelinesSinkCondition) *ListPipelinesResponseBodyPipelinesSink {
	s.Condition = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSink) SetDataset(v *ListPipelinesResponseBodyPipelinesSinkDataset) *ListPipelinesResponseBodyPipelinesSink {
	s.Dataset = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSink) SetType(v string) *ListPipelinesResponseBodyPipelinesSink {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSink) Validate() error {
	if s.Condition != nil {
		if err := s.Condition.Validate(); err != nil {
			return err
		}
	}
	if s.Dataset != nil {
		if err := s.Dataset.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSinkCondition struct {
	// The default sink used when no conditional route is matched.
	DefaultSink *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink `json:"defaultSink,omitempty" xml:"defaultSink,omitempty" type:"Struct"`
	// The route matching mode. Currently, only all is supported.
	//
	// example:
	//
	// all
	MatchMode *string `json:"matchMode,omitempty" xml:"matchMode,omitempty"`
	// The list of conditional routes.
	Routes []*ListPipelinesResponseBodyPipelinesSinkConditionRoutes `json:"routes,omitempty" xml:"routes,omitempty" type:"Repeated"`
}

func (s ListPipelinesResponseBodyPipelinesSinkCondition) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkCondition) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) GetDefaultSink() *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink {
	return s.DefaultSink
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) GetMatchMode() *string {
	return s.MatchMode
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) GetRoutes() []*ListPipelinesResponseBodyPipelinesSinkConditionRoutes {
	return s.Routes
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) SetDefaultSink(v *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) *ListPipelinesResponseBodyPipelinesSinkCondition {
	s.DefaultSink = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) SetMatchMode(v string) *ListPipelinesResponseBodyPipelinesSinkCondition {
	s.MatchMode = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) SetRoutes(v []*ListPipelinesResponseBodyPipelinesSinkConditionRoutes) *ListPipelinesResponseBodyPipelinesSinkCondition {
	s.Routes = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkCondition) Validate() error {
	if s.DefaultSink != nil {
		if err := s.DefaultSink.Validate(); err != nil {
			return err
		}
	}
	if s.Routes != nil {
		for _, item := range s.Routes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink struct {
	// The default destination dataset.
	Dataset *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset `json:"dataset,omitempty" xml:"dataset,omitempty" type:"Struct"`
	// The default sink type. Currently, only dataset is supported.
	//
	// example:
	//
	// dataset
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) GetDataset() *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) SetDataset(v *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink {
	s.Dataset = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) SetType(v string) *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSink) Validate() error {
	if s.Dataset != nil {
		if err := s.Dataset.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset struct {
	// The name of the AgentSpace to which the default destination dataset belongs.
	//
	// example:
	//
	// my-agent-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The name of the default destination dataset.
	//
	// example:
	//
	// other-result
	Dataset *string `json:"dataset,omitempty" xml:"dataset,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) GetDataset() *string {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) SetAgentSpace(v string) *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset {
	s.AgentSpace = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) SetDataset(v string) *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset {
	s.Dataset = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionDefaultSinkDataset) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSinkConditionRoutes struct {
	// The route expression in Search Processing Language (SPL). Only where, project, and extend are supported.
	//
	// example:
	//
	// 	- | where intent = \"refund\"
	Expression *string `json:"expression,omitempty" xml:"expression,omitempty"`
	// The route ID.
	//
	// example:
	//
	// refund
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The sink for the route.
	Sink *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink `json:"sink,omitempty" xml:"sink,omitempty" type:"Struct"`
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutes) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutes) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) GetExpression() *string {
	return s.Expression
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) GetId() *string {
	return s.Id
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) GetSink() *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink {
	return s.Sink
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) SetExpression(v string) *ListPipelinesResponseBodyPipelinesSinkConditionRoutes {
	s.Expression = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) SetId(v string) *ListPipelinesResponseBodyPipelinesSinkConditionRoutes {
	s.Id = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) SetSink(v *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) *ListPipelinesResponseBodyPipelinesSinkConditionRoutes {
	s.Sink = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutes) Validate() error {
	if s.Sink != nil {
		if err := s.Sink.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink struct {
	// The destination dataset for the route.
	Dataset *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset `json:"dataset,omitempty" xml:"dataset,omitempty" type:"Struct"`
	// The sink type for the route. Currently, only dataset is supported.
	//
	// example:
	//
	// dataset
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) GetDataset() *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) SetDataset(v *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink {
	s.Dataset = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) SetType(v string) *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSink) Validate() error {
	if s.Dataset != nil {
		if err := s.Dataset.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset struct {
	// The name of the AgentSpace to which the destination dataset belongs.
	//
	// example:
	//
	// my-agent-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The name of the destination dataset.
	//
	// example:
	//
	// refund-result
	Dataset *string `json:"dataset,omitempty" xml:"dataset,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) GetDataset() *string {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) SetAgentSpace(v string) *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset {
	s.AgentSpace = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) SetDataset(v string) *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset {
	s.Dataset = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkConditionRoutesSinkDataset) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSinkDataset struct {
	// The name of the AgentSpace to which the destination dataset belongs.
	//
	// example:
	//
	// my-agent-space
	AgentSpace *string `json:"agentSpace,omitempty" xml:"agentSpace,omitempty"`
	// The name of the destination dataset.
	//
	// example:
	//
	// my-dataset
	Dataset *string `json:"dataset,omitempty" xml:"dataset,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSinkDataset) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSinkDataset) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSinkDataset) GetAgentSpace() *string {
	return s.AgentSpace
}

func (s *ListPipelinesResponseBodyPipelinesSinkDataset) GetDataset() *string {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSinkDataset) SetAgentSpace(v string) *ListPipelinesResponseBodyPipelinesSinkDataset {
	s.AgentSpace = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkDataset) SetDataset(v string) *ListPipelinesResponseBodyPipelinesSinkDataset {
	s.Dataset = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSinkDataset) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSource struct {
	// The Dataset datasource config under the current AgentSpace.
	//
	// example:
	//
	// {"dataset":"my-dataset","filter":"status = \"pending\""}
	Dataset *ListPipelinesResponseBodyPipelinesSourceDataset `json:"dataset,omitempty" xml:"dataset,omitempty" type:"Struct"`
	// The input fields and their types. For OSS sources, the fields are derived from the file structure.
	//
	// example:
	//
	// [{"name":"question","type":"text"}]
	InputFields []*ListPipelinesResponseBodyPipelinesSourceInputFields `json:"inputFields,omitempty" xml:"inputFields,omitempty" type:"Repeated"`
	// The SLS Logstore datasource config.
	//
	// example:
	//
	// {"project":"my-sls-project","logstore":"agent-logs"}
	Logstore *ListPipelinesResponseBodyPipelinesSourceLogstore `json:"logstore,omitempty" xml:"logstore,omitempty" type:"Struct"`
	// When source.type is set to oss, source.oss echoes format, region, roleArn, and uri. The initial version does not have available formatOptions configuration keys, and empty configurations do not appear in the response.
	//
	// example:
	//
	// {"format":"lerobot","region":"cn-beijing","roleArn":"acs:ram::1234567890123456:role/oss-reader","uri":"oss://example-bucket/robot-datasets/example/"}
	Oss *PipelineOssSource `json:"oss,omitempty" xml:"oss,omitempty"`
	// The trajectory data configuration. This parameter is optional and takes effect only when the type is trace. It retrieves ATIF standard trajectory data from the trajectory cleaning service and extends the data by feature.
	//
	// example:
	//
	// {"enrich":{"enabled":true,"columns":["input","output"]}}
	Trajectory *ListPipelinesResponseBodyPipelinesSourceTrajectory `json:"trajectory,omitempty" xml:"trajectory,omitempty" type:"Struct"`
	// The type of the data source. Valid values: logstore, dataset, trace, and oss. The trace value indicates a trace signal-driven processing mode. The validity of the enumerated values is verified by the server.
	//
	// example:
	//
	// dataset
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSource) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSource) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetDataset() *ListPipelinesResponseBodyPipelinesSourceDataset {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetInputFields() []*ListPipelinesResponseBodyPipelinesSourceInputFields {
	return s.InputFields
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetLogstore() *ListPipelinesResponseBodyPipelinesSourceLogstore {
	return s.Logstore
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetOss() *PipelineOssSource {
	return s.Oss
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetTrajectory() *ListPipelinesResponseBodyPipelinesSourceTrajectory {
	return s.Trajectory
}

func (s *ListPipelinesResponseBodyPipelinesSource) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetDataset(v *ListPipelinesResponseBodyPipelinesSourceDataset) *ListPipelinesResponseBodyPipelinesSource {
	s.Dataset = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetInputFields(v []*ListPipelinesResponseBodyPipelinesSourceInputFields) *ListPipelinesResponseBodyPipelinesSource {
	s.InputFields = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetLogstore(v *ListPipelinesResponseBodyPipelinesSourceLogstore) *ListPipelinesResponseBodyPipelinesSource {
	s.Logstore = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetOss(v *PipelineOssSource) *ListPipelinesResponseBodyPipelinesSource {
	s.Oss = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetTrajectory(v *ListPipelinesResponseBodyPipelinesSourceTrajectory) *ListPipelinesResponseBodyPipelinesSource {
	s.Trajectory = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) SetType(v string) *ListPipelinesResponseBodyPipelinesSource {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSource) Validate() error {
	if s.Dataset != nil {
		if err := s.Dataset.Validate(); err != nil {
			return err
		}
	}
	if s.InputFields != nil {
		for _, item := range s.InputFields {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Logstore != nil {
		if err := s.Logstore.Validate(); err != nil {
			return err
		}
	}
	if s.Oss != nil {
		if err := s.Oss.Validate(); err != nil {
			return err
		}
	}
	if s.Trajectory != nil {
		if err := s.Trajectory.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSourceDataset struct {
	// The name of the source dataset.
	//
	// example:
	//
	// my-dataset
	Dataset *string `json:"dataset,omitempty" xml:"dataset,omitempty"`
	// The data filtering conditions for the dataset.
	//
	// example:
	//
	// status = \"pending\"
	Filter *string `json:"filter,omitempty" xml:"filter,omitempty"`
	// The version of the source dataset.
	//
	// example:
	//
	// v1
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSourceDataset) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSourceDataset) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) GetDataset() *string {
	return s.Dataset
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) GetFilter() *string {
	return s.Filter
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) GetVersion() *string {
	return s.Version
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) SetDataset(v string) *ListPipelinesResponseBodyPipelinesSourceDataset {
	s.Dataset = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) SetFilter(v string) *ListPipelinesResponseBodyPipelinesSourceDataset {
	s.Filter = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) SetVersion(v string) *ListPipelinesResponseBodyPipelinesSourceDataset {
	s.Version = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceDataset) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSourceInputFields struct {
	// The name of the field.
	//
	// example:
	//
	// question
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The type of the field. Valid values: text, long, double, and json.
	//
	// example:
	//
	// text
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSourceInputFields) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSourceInputFields) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSourceInputFields) GetName() *string {
	return s.Name
}

func (s *ListPipelinesResponseBodyPipelinesSourceInputFields) GetType() *string {
	return s.Type
}

func (s *ListPipelinesResponseBodyPipelinesSourceInputFields) SetName(v string) *ListPipelinesResponseBodyPipelinesSourceInputFields {
	s.Name = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceInputFields) SetType(v string) *ListPipelinesResponseBodyPipelinesSourceInputFields {
	s.Type = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceInputFields) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSourceLogstore struct {
	// The name of the SLS Logstore.
	//
	// example:
	//
	// my-sls-logstore
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the SLS project.
	//
	// example:
	//
	// my-sls-project
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The filtered query statement, which uses the SLS query and analysis syntax.
	//
	// example:
	//
	// 	- | SELECT *
	Query *string `json:"query,omitempty" xml:"query,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSourceLogstore) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSourceLogstore) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) GetLogstore() *string {
	return s.Logstore
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) GetProject() *string {
	return s.Project
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) GetQuery() *string {
	return s.Query
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) SetLogstore(v string) *ListPipelinesResponseBodyPipelinesSourceLogstore {
	s.Logstore = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) SetProject(v string) *ListPipelinesResponseBodyPipelinesSourceLogstore {
	s.Project = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) SetQuery(v string) *ListPipelinesResponseBodyPipelinesSourceLogstore {
	s.Query = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceLogstore) Validate() error {
	return dara.Validate(s)
}

type ListPipelinesResponseBodyPipelinesSourceTrajectory struct {
	// The trajectory enrichment configuration. It mounts trajectory data into the cleaning result by trace_id. When writing to the dataset, the data is stored in the fixed column agent_trajectory, and the column value is the trajectory JSON content.
	//
	// example:
	//
	// {"enabled":true,"columns":["input","output"]}
	Enrich *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich `json:"enrich,omitempty" xml:"enrich,omitempty" type:"Struct"`
}

func (s ListPipelinesResponseBodyPipelinesSourceTrajectory) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSourceTrajectory) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectory) GetEnrich() *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich {
	return s.Enrich
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectory) SetEnrich(v *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) *ListPipelinesResponseBodyPipelinesSourceTrajectory {
	s.Enrich = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectory) Validate() error {
	if s.Enrich != nil {
		if err := s.Enrich.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich struct {
	// The list of enrichment columns. This parameter is retained for compatibility. The current implementation outputs a single fixed column named agent_trajectory, and this parameter no longer affects the output.
	//
	// example:
	//
	// ["input","output","session_id"]
	Columns []*string `json:"columns,omitempty" xml:"columns,omitempty" type:"Repeated"`
	// Specifies whether to enable trajectory enrichment.
	//
	// example:
	//
	// false
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) String() string {
	return dara.Prettify(s)
}

func (s ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) GoString() string {
	return s.String()
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) GetColumns() []*string {
	return s.Columns
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) SetColumns(v []*string) *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich {
	s.Columns = v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) SetEnabled(v bool) *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich {
	s.Enabled = &v
	return s
}

func (s *ListPipelinesResponseBodyPipelinesSourceTrajectoryEnrich) Validate() error {
	return dara.Validate(s)
}
