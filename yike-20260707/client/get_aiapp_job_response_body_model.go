// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAIAppJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAIAppJob(v *GetAIAppJobResponseBodyAIAppJob) *GetAIAppJobResponseBody
	GetAIAppJob() *GetAIAppJobResponseBodyAIAppJob
	SetArtifacts(v []*GetAIAppJobResponseBodyArtifacts) *GetAIAppJobResponseBody
	GetArtifacts() []*GetAIAppJobResponseBodyArtifacts
	SetRequestId(v string) *GetAIAppJobResponseBody
	GetRequestId() *string
}

type GetAIAppJobResponseBody struct {
	// The task information.
	AIAppJob *GetAIAppJobResponseBodyAIAppJob `json:"AIAppJob,omitempty" xml:"AIAppJob,omitempty" type:"Struct"`
	// The output artifacts.
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "Status": "completed",
	//
	//     "Type": "image",
	//
	//     "Url": "xxx",
	//
	//     "Name": "blue.png"
	//
	//   },
	//
	//   {
	//
	//     "Status": "completed",
	//
	//     "Type": "image",
	//
	//     "Url": "xxx",
	//
	//     "Name": "red.png"
	//
	//   }
	//
	// ]
	Artifacts []*GetAIAppJobResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// ******11-DB8D-4A9A-875B-275798******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAIAppJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAIAppJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetAIAppJobResponseBody) GetAIAppJob() *GetAIAppJobResponseBodyAIAppJob {
	return s.AIAppJob
}

func (s *GetAIAppJobResponseBody) GetArtifacts() []*GetAIAppJobResponseBodyArtifacts {
	return s.Artifacts
}

func (s *GetAIAppJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAIAppJobResponseBody) SetAIAppJob(v *GetAIAppJobResponseBodyAIAppJob) *GetAIAppJobResponseBody {
	s.AIAppJob = v
	return s
}

func (s *GetAIAppJobResponseBody) SetArtifacts(v []*GetAIAppJobResponseBodyArtifacts) *GetAIAppJobResponseBody {
	s.Artifacts = v
	return s
}

func (s *GetAIAppJobResponseBody) SetRequestId(v string) *GetAIAppJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAIAppJobResponseBody) Validate() error {
	if s.AIAppJob != nil {
		if err := s.AIAppJob.Validate(); err != nil {
			return err
		}
	}
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAIAppJobResponseBodyAIAppJob struct {
	// The creation time of the task.
	//
	// example:
	//
	// 2026-10-06T02:06:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The execution scope.
	//
	// example:
	//
	// NODE
	ExecutionScope *string `json:"ExecutionScope,omitempty" xml:"ExecutionScope,omitempty"`
	// The end time of the task.
	//
	// example:
	//
	// 2026-10-06T16:59:25Z
	FinishTime *string `json:"FinishTime,omitempty" xml:"FinishTime,omitempty"`
	// The task ID.
	//
	// example:
	//
	// a2880a70cec1414cac476bce0bd39ad7
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The node results of the workflow task. The content is in JSON format and varies based on the workflow configuration.
	//
	// example:
	//
	// {\"Key\":\"Value\"}
	NodeResults *string `json:"NodeResults,omitempty" xml:"NodeResults,omitempty"`
	// The list of node run records. You can associate the records with nodes in the workflow by NodeId to view the execution status, outputs, and generated artifacts.
	NodeRuns []*GetAIAppJobResponseBodyAIAppJobNodeRuns `json:"NodeRuns,omitempty" xml:"NodeRuns,omitempty" type:"Repeated"`
	// The task outputs.
	//
	// example:
	//
	// {\"Status\":\"Success\"}
	Outputs *string `json:"Outputs,omitempty" xml:"Outputs,omitempty"`
	// The node run record identifier.
	//
	// example:
	//
	// job-example
	RunId *string `json:"RunId,omitempty" xml:"RunId,omitempty"`
	// The task status. Valid values:
	//
	// - init: The task is created.
	//
	// - running: The task is running.
	//
	// - succeeded: The task execution succeeded.
	//
	// - failed: The task execution failed.
	//
	// - stopped: The task is stopped.
	//
	// example:
	//
	// succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The token consumption of the LLM nodes in the workflow.
	//
	// example:
	//
	// {\"total_token\":\"123\"}
	Usage *string `json:"Usage,omitempty" xml:"Usage,omitempty"`
	// The custom information.
	//
	// example:
	//
	// {\"Key\":\"Value\"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
	// The application version.
	//
	// example:
	//
	// 6414082205852633601002
	Version *string `json:"Version,omitempty" xml:"Version,omitempty"`
}

func (s GetAIAppJobResponseBodyAIAppJob) String() string {
	return dara.Prettify(s)
}

func (s GetAIAppJobResponseBodyAIAppJob) GoString() string {
	return s.String()
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetExecutionScope() *string {
	return s.ExecutionScope
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetFinishTime() *string {
	return s.FinishTime
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetJobId() *string {
	return s.JobId
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetNodeResults() *string {
	return s.NodeResults
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetNodeRuns() []*GetAIAppJobResponseBodyAIAppJobNodeRuns {
	return s.NodeRuns
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetOutputs() *string {
	return s.Outputs
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetRunId() *string {
	return s.RunId
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetStatus() *string {
	return s.Status
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetUsage() *string {
	return s.Usage
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetUserData() *string {
	return s.UserData
}

func (s *GetAIAppJobResponseBodyAIAppJob) GetVersion() *string {
	return s.Version
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetCreateTime(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.CreateTime = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetExecutionScope(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.ExecutionScope = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetFinishTime(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.FinishTime = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetJobId(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.JobId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetNodeResults(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.NodeResults = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetNodeRuns(v []*GetAIAppJobResponseBodyAIAppJobNodeRuns) *GetAIAppJobResponseBodyAIAppJob {
	s.NodeRuns = v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetOutputs(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.Outputs = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetRunId(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.RunId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetStatus(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.Status = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetUsage(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.Usage = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetUserData(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.UserData = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) SetVersion(v string) *GetAIAppJobResponseBodyAIAppJob {
	s.Version = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJob) Validate() error {
	if s.NodeRuns != nil {
		for _, item := range s.NodeRuns {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAIAppJobResponseBodyAIAppJobNodeRuns struct {
	// The list of artifacts generated by the current node, including information such as the artifact name, type, and generation status.
	Artifacts []*GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The original output object returned by the child workflow called by the current node. This field may be empty if the child workflow is not executed or no output is obtained.
	//
	// example:
	//
	// {"Status":"Success","Total":391}
	ChildOutputs interface{} `json:"ChildOutputs,omitempty" xml:"ChildOutputs,omitempty"`
	// The child task status.
	//
	// example:
	//
	// succeeded
	ChildStatus *string `json:"ChildStatus,omitempty" xml:"ChildStatus,omitempty"`
	// The child task ID.
	//
	// example:
	//
	// child-task-example
	ChildTaskId *string `json:"ChildTaskId,omitempty" xml:"ChildTaskId,omitempty"`
	// The node error message.
	//
	// example:
	//
	// example-error
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The business node ID.
	//
	// example:
	//
	// llm
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
	// The run node type.
	//
	// example:
	//
	// code
	NodeType *string `json:"NodeType,omitempty" xml:"NodeType,omitempty"`
	// The node version ID.
	//
	// example:
	//
	// node-version-example
	NodeVersionId *string `json:"NodeVersionId,omitempty" xml:"NodeVersionId,omitempty"`
	// The output data of the current node. The field names and types are determined by the output definition of the node.
	//
	// example:
	//
	// {"Total":391}
	Outputs interface{} `json:"Outputs,omitempty" xml:"Outputs,omitempty"`
	// The node status.
	//
	// example:
	//
	// succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetAIAppJobResponseBodyAIAppJobNodeRuns) String() string {
	return dara.Prettify(s)
}

func (s GetAIAppJobResponseBodyAIAppJobNodeRuns) GoString() string {
	return s.String()
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetArtifacts() []*GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	return s.Artifacts
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetChildOutputs() interface{} {
	return s.ChildOutputs
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetChildStatus() *string {
	return s.ChildStatus
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetChildTaskId() *string {
	return s.ChildTaskId
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetNodeId() *string {
	return s.NodeId
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetNodeType() *string {
	return s.NodeType
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetNodeVersionId() *string {
	return s.NodeVersionId
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetOutputs() interface{} {
	return s.Outputs
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) GetStatus() *string {
	return s.Status
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetArtifacts(v []*GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.Artifacts = v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetChildOutputs(v interface{}) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.ChildOutputs = v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetChildStatus(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.ChildStatus = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetChildTaskId(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.ChildTaskId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetErrorMessage(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.ErrorMessage = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetNodeId(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.NodeId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetNodeType(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.NodeType = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetNodeVersionId(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.NodeVersionId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetOutputs(v interface{}) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.Outputs = v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) SetStatus(v string) *GetAIAppJobResponseBodyAIAppJobNodeRuns {
	s.Status = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRuns) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts struct {
	// The artifact ID.
	//
	// example:
	//
	// asset-example
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The text content of the artifact.
	//
	// example:
	//
	// Sample description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The artifact name.
	//
	// example:
	//
	// llm-response
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The artifact status.
	//
	// example:
	//
	// completed
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type.
	//
	// example:
	//
	// mainBody
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The artifact URL.
	//
	// example:
	//
	// https://example.com/asset.png
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) String() string {
	return dara.Prettify(s)
}

func (s GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GoString() string {
	return s.String()
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetDescription() *string {
	return s.Description
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetName() *string {
	return s.Name
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetStatus() *string {
	return s.Status
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetType() *string {
	return s.Type
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) GetUrl() *string {
	return s.Url
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetAssetId(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.AssetId = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetDescription(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.Description = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetName(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.Name = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetStatus(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.Status = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetType(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.Type = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) SetUrl(v string) *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts {
	s.Url = &v
	return s
}

func (s *GetAIAppJobResponseBodyAIAppJobNodeRunsArtifacts) Validate() error {
	return dara.Validate(s)
}

type GetAIAppJobResponseBodyArtifacts struct {
	// The artifact ID, which is the media asset ID obtained after registration.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The artifact name.
	//
	// example:
	//
	// test_00x
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The artifact status.
	//
	// example:
	//
	// completed
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type. Valid values: image, audio, video, document, and text.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The artifact URL.
	//
	// example:
	//
	// https://img.alicdn.com/imgextra/i1/O1CN0157aHKQ1LlJ45vCQ8w_!!6000000001339-0-tps-1080-773.jpg
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s GetAIAppJobResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s GetAIAppJobResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *GetAIAppJobResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *GetAIAppJobResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *GetAIAppJobResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *GetAIAppJobResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *GetAIAppJobResponseBodyArtifacts) GetUrl() *string {
	return s.Url
}

func (s *GetAIAppJobResponseBodyArtifacts) SetAssetId(v string) *GetAIAppJobResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *GetAIAppJobResponseBodyArtifacts) SetName(v string) *GetAIAppJobResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *GetAIAppJobResponseBodyArtifacts) SetStatus(v string) *GetAIAppJobResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *GetAIAppJobResponseBodyArtifacts) SetType(v string) *GetAIAppJobResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *GetAIAppJobResponseBodyArtifacts) SetUrl(v string) *GetAIAppJobResponseBodyArtifacts {
	s.Url = &v
	return s
}

func (s *GetAIAppJobResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}
