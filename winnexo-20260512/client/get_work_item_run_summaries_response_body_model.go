// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkItemRunSummariesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetWorkItemRunSummariesResponseBody
	GetCode() *string
	SetItems(v []*GetWorkItemRunSummariesResponseBodyItems) *GetWorkItemRunSummariesResponseBody
	GetItems() []*GetWorkItemRunSummariesResponseBodyItems
	SetMessage(v string) *GetWorkItemRunSummariesResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetWorkItemRunSummariesResponseBody
	GetRequestId() *string
}

type GetWorkItemRunSummariesResponseBody struct {
	// The common business status code.
	//
	// example:
	//
	// 200
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The run summaries generated for the current plan and current turn. Old summaries are not returned until new summaries are generated for rerun affected nodes.
	//
	// example:
	//
	// [{"attemptId":"attempt_1","planId":"plan_v3","nodeKey":"query.amount","nodeStatus":"COMPLETED"}]
	Items []*GetWorkItemRunSummariesResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The common error description.
	//
	// example:
	//
	// The requested resource does not exist
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request tracking ID.
	//
	// example:
	//
	// 019FF406-1B10-0065-A97D-2D1920C2A03D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetWorkItemRunSummariesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkItemRunSummariesResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkItemRunSummariesResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetWorkItemRunSummariesResponseBody) GetItems() []*GetWorkItemRunSummariesResponseBodyItems {
	return s.Items
}

func (s *GetWorkItemRunSummariesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetWorkItemRunSummariesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkItemRunSummariesResponseBody) SetCode(v string) *GetWorkItemRunSummariesResponseBody {
	s.Code = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBody) SetItems(v []*GetWorkItemRunSummariesResponseBodyItems) *GetWorkItemRunSummariesResponseBody {
	s.Items = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBody) SetMessage(v string) *GetWorkItemRunSummariesResponseBody {
	s.Message = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBody) SetRequestId(v string) *GetWorkItemRunSummariesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkItemRunSummariesResponseBodyItems struct {
	// The node attempt ID.
	//
	// example:
	//
	// attempt_1
	AttemptId *string `json:"attemptId,omitempty" xml:"attemptId,omitempty"`
	// The node attempt sequence number, starting from 1.
	//
	// example:
	//
	// 1
	AttemptSeq *int64 `json:"attemptSeq,omitempty" xml:"attemptSeq,omitempty"`
	// The executor ID.
	//
	// example:
	//
	// agent_1001
	ExecutorId *string `json:"executorId,omitempty" xml:"executorId,omitempty"`
	// The executor name.
	//
	// example:
	//
	// Sales Analysis Assistant
	ExecutorName *string `json:"executorName,omitempty" xml:"executorName,omitempty"`
	// The executor type, such as AGENT or HUMAN.
	//
	// example:
	//
	// AGENT
	ExecutorType *string `json:"executorType,omitempty" xml:"executorType,omitempty"`
	// The end time of the node, in ISO8601 format.
	//
	// example:
	//
	// 2026-11-05T08:05:00Z
	FinishedAt *string `json:"finishedAt,omitempty" xml:"finishedAt,omitempty"`
	// The node key.
	//
	// example:
	//
	// query.amount
	NodeKey *string `json:"nodeKey,omitempty" xml:"nodeKey,omitempty"`
	// The node name.
	//
	// example:
	//
	// Query sales amount
	NodeName *string `json:"nodeName,omitempty" xml:"nodeName,omitempty"`
	// The node status, such as COMPLETED or FAILED.
	//
	// example:
	//
	// COMPLETED
	NodeStatus *string `json:"nodeStatus,omitempty" xml:"nodeStatus,omitempty"`
	// The ID of the associated physical plan.
	//
	// example:
	//
	// plan_v3
	PlanId *string `json:"planId,omitempty" xml:"planId,omitempty"`
	// The node execution result, as a JSON object.
	//
	// example:
	//
	// {"rows":3}
	Result interface{} `json:"result,omitempty" xml:"result,omitempty"`
	// The body of the run summary. This field is empty if the summary is not generated.
	//
	// example:
	//
	// Sales amount query completed, returning 3 rows of data
	RunSummary interface{} `json:"runSummary,omitempty" xml:"runSummary,omitempty"`
	// The reason for the run summary failure. This field is empty if the generation is successful.
	//
	// example:
	//
	// Model invocation timed out
	RunSummaryError *string `json:"runSummaryError,omitempty" xml:"runSummaryError,omitempty"`
	// 运行总结报告文件；历史文本总结或文件尚未生成时为空
	//
	// example:
	//
	// {"artifactId":"art_1","fileName":"运行总结.md","contentType":"text/markdown","refUrl":"/api/v1/collaboration-groups/work-items/artifacts/access?...","previewable":true,"downloadable":true}
	RunSummaryFile *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile `json:"runSummaryFile,omitempty" xml:"runSummaryFile,omitempty" type:"Struct"`
	// The generation time of the run summary, in ISO8601 format.
	//
	// example:
	//
	// 2026-11-05T08:06:00Z
	RunSummaryGeneratedAt *string `json:"runSummaryGeneratedAt,omitempty" xml:"runSummaryGeneratedAt,omitempty"`
	// The list of data sources referenced by the run summary.
	//
	// example:
	//
	// [{"name":"report.md"}]
	RunSummarySources []interface{} `json:"runSummarySources,omitempty" xml:"runSummarySources,omitempty" type:"Repeated"`
	// The generation status of the run summary, such as COMPLETED, FAILED, or PROCESSING.
	//
	// example:
	//
	// COMPLETED
	RunSummaryStatus *string `json:"runSummaryStatus,omitempty" xml:"runSummaryStatus,omitempty"`
	// The list of tools used by the run summary.
	//
	// example:
	//
	// [{"type":"SKILL","name":"sql_query"}]
	RunSummaryTools []*GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools `json:"runSummaryTools,omitempty" xml:"runSummaryTools,omitempty" type:"Repeated"`
	// The start time of the node, in ISO8601 format.
	//
	// example:
	//
	// 2026-11-05T08:00:00Z
	StartedAt *string `json:"startedAt,omitempty" xml:"startedAt,omitempty"`
	// The node turn sequence number, starting from 1.
	//
	// example:
	//
	// 1
	TurnSeq *int64 `json:"turnSeq,omitempty" xml:"turnSeq,omitempty"`
}

func (s GetWorkItemRunSummariesResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s GetWorkItemRunSummariesResponseBodyItems) GoString() string {
	return s.String()
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetAttemptId() *string {
	return s.AttemptId
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetAttemptSeq() *int64 {
	return s.AttemptSeq
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetExecutorId() *string {
	return s.ExecutorId
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetExecutorName() *string {
	return s.ExecutorName
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetExecutorType() *string {
	return s.ExecutorType
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetNodeKey() *string {
	return s.NodeKey
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetNodeName() *string {
	return s.NodeName
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetNodeStatus() *string {
	return s.NodeStatus
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetPlanId() *string {
	return s.PlanId
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetResult() interface{} {
	return s.Result
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummary() interface{} {
	return s.RunSummary
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummaryError() *string {
	return s.RunSummaryError
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummaryFile() *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	return s.RunSummaryFile
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummaryGeneratedAt() *string {
	return s.RunSummaryGeneratedAt
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummarySources() []interface{} {
	return s.RunSummarySources
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummaryStatus() *string {
	return s.RunSummaryStatus
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetRunSummaryTools() []*GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools {
	return s.RunSummaryTools
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetStartedAt() *string {
	return s.StartedAt
}

func (s *GetWorkItemRunSummariesResponseBodyItems) GetTurnSeq() *int64 {
	return s.TurnSeq
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetAttemptId(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.AttemptId = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetAttemptSeq(v int64) *GetWorkItemRunSummariesResponseBodyItems {
	s.AttemptSeq = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetExecutorId(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.ExecutorId = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetExecutorName(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.ExecutorName = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetExecutorType(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.ExecutorType = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetFinishedAt(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.FinishedAt = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetNodeKey(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.NodeKey = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetNodeName(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.NodeName = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetNodeStatus(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.NodeStatus = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetPlanId(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.PlanId = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetResult(v interface{}) *GetWorkItemRunSummariesResponseBodyItems {
	s.Result = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummary(v interface{}) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummary = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummaryError(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummaryError = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummaryFile(v *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummaryFile = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummaryGeneratedAt(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummaryGeneratedAt = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummarySources(v []interface{}) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummarySources = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummaryStatus(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummaryStatus = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetRunSummaryTools(v []*GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) *GetWorkItemRunSummariesResponseBodyItems {
	s.RunSummaryTools = v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetStartedAt(v string) *GetWorkItemRunSummariesResponseBodyItems {
	s.StartedAt = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) SetTurnSeq(v int64) *GetWorkItemRunSummariesResponseBodyItems {
	s.TurnSeq = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItems) Validate() error {
	if s.RunSummaryFile != nil {
		if err := s.RunSummaryFile.Validate(); err != nil {
			return err
		}
	}
	if s.RunSummaryTools != nil {
		for _, item := range s.RunSummaryTools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile struct {
	// 工作项文件 ID
	//
	// example:
	//
	// art_1
	ArtifactId *string `json:"artifactId,omitempty" xml:"artifactId,omitempty"`
	// 文件内容类型
	//
	// example:
	//
	// text/markdown
	ContentType *string `json:"contentType,omitempty" xml:"contentType,omitempty"`
	// 是否支持下载
	//
	// example:
	//
	// true
	Downloadable *bool `json:"downloadable,omitempty" xml:"downloadable,omitempty"`
	// 报告文件名
	//
	// example:
	//
	// 运行总结.md
	FileName *string `json:"fileName,omitempty" xml:"fileName,omitempty"`
	// 是否支持在线预览
	//
	// example:
	//
	// true
	Previewable *bool `json:"previewable,omitempty" xml:"previewable,omitempty"`
	// 需重新鉴权的文件访问入口
	//
	// example:
	//
	// /api/v1/collaboration-groups/work-items/artifacts/access
	RefUrl *string `json:"refUrl,omitempty" xml:"refUrl,omitempty"`
}

func (s GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) String() string {
	return dara.Prettify(s)
}

func (s GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GoString() string {
	return s.String()
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetArtifactId() *string {
	return s.ArtifactId
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetContentType() *string {
	return s.ContentType
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetDownloadable() *bool {
	return s.Downloadable
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetFileName() *string {
	return s.FileName
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetPreviewable() *bool {
	return s.Previewable
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) GetRefUrl() *string {
	return s.RefUrl
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetArtifactId(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.ArtifactId = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetContentType(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.ContentType = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetDownloadable(v bool) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.Downloadable = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetFileName(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.FileName = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetPreviewable(v bool) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.Previewable = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) SetRefUrl(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile {
	s.RefUrl = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryFile) Validate() error {
	return dara.Validate(s)
}

type GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools struct {
	// The tool name.
	//
	// example:
	//
	// Sales Analysis Assistant
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tool type, such as SKILL or MCP.
	//
	// example:
	//
	// AGENT
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) String() string {
	return dara.Prettify(s)
}

func (s GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) GoString() string {
	return s.String()
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) GetName() *string {
	return s.Name
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) GetType() *string {
	return s.Type
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) SetName(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools {
	s.Name = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) SetType(v string) *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools {
	s.Type = &v
	return s
}

func (s *GetWorkItemRunSummariesResponseBodyItemsRunSummaryTools) Validate() error {
	return dara.Validate(s)
}
