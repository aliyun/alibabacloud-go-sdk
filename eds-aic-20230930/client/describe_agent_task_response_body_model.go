// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAgentTaskResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeAgentTaskResponseBody
	GetCode() *string
	SetCount(v int32) *DescribeAgentTaskResponseBody
	GetCount() *int32
	SetMessage(v string) *DescribeAgentTaskResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeAgentTaskResponseBody
	GetRequestId() *string
	SetTasks(v []*DescribeAgentTaskResponseBodyTasks) *DescribeAgentTaskResponseBody
	GetTasks() []*DescribeAgentTaskResponseBodyTasks
}

type DescribeAgentTaskResponseBody struct {
	// The API status code.
	//
	// example:
	//
	// For example, "200" indicates success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The number of tasks.
	//
	// example:
	//
	// 1
	Count *int32 `json:"Count,omitempty" xml:"Count,omitempty"`
	// The response message.
	//
	// example:
	//
	// Success.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 310A783E-CC46-5452-A8A3-71AE5DB5****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of tasks.
	Tasks []*DescribeAgentTaskResponseBodyTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Repeated"`
}

func (s DescribeAgentTaskResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAgentTaskResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAgentTaskResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeAgentTaskResponseBody) GetCount() *int32 {
	return s.Count
}

func (s *DescribeAgentTaskResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeAgentTaskResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAgentTaskResponseBody) GetTasks() []*DescribeAgentTaskResponseBodyTasks {
	return s.Tasks
}

func (s *DescribeAgentTaskResponseBody) SetCode(v string) *DescribeAgentTaskResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeAgentTaskResponseBody) SetCount(v int32) *DescribeAgentTaskResponseBody {
	s.Count = &v
	return s
}

func (s *DescribeAgentTaskResponseBody) SetMessage(v string) *DescribeAgentTaskResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeAgentTaskResponseBody) SetRequestId(v string) *DescribeAgentTaskResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAgentTaskResponseBody) SetTasks(v []*DescribeAgentTaskResponseBodyTasks) *DescribeAgentTaskResponseBody {
	s.Tasks = v
	return s
}

func (s *DescribeAgentTaskResponseBody) Validate() error {
	if s.Tasks != nil {
		for _, item := range s.Tasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAgentTaskResponseBodyTasks struct {
	// The ID of the custom agent bound to the task. An empty string is returned if no binding record exists for existing tasks.
	//
	// example:
	//
	// agt-0hbe4n5gm9uc*****
	AgentId *string `json:"AgentId,omitempty" xml:"AgentId,omitempty"`
	// The number of task artifacts.
	//
	// example:
	//
	// 2
	ArtifactCount *int32 `json:"ArtifactCount,omitempty" xml:"ArtifactCount,omitempty"`
	// The list of uploaded task artifacts.
	Artifacts []*DescribeAgentTaskResponseBodyTasksArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The current status of the task. Valid values:
	//
	// - PENDING: The task is being created.
	//
	// - RUNNING: The task is running.
	//
	// - COMPLETED: The task is completed.
	//
	// - FAILED: The task failed.
	//
	// - TIMEOUT: The task execution timed out.
	//
	// example:
	//
	// COMPLETED
	CurrentStatus *string `json:"CurrentStatus,omitempty" xml:"CurrentStatus,omitempty"`
	// The source of the digest. Valid values:
	//
	// - PROMPT_AUTO: Automatically generated.
	//
	// - RESULT_AUTO: Refined from the result.
	//
	// - USER: Edited by the user.
	//
	// example:
	//
	// PROMPT_AUTO
	DigestSource *string `json:"DigestSource,omitempty" xml:"DigestSource,omitempty"`
	// The reason for the task failure. This field is empty if the task succeeds. It exposes task_info.failed_reason to display failure details to users. Supported only in version 2612W1.
	//
	// example:
	//
	// Command execution failed
	FailedReason *string `json:"FailedReason,omitempty" xml:"FailedReason,omitempty"`
	// The list of task attachments. This list persists after a page refresh. The control plane stores stable references and returns freshly signed download URLs with the attachment role when this field is returned. This field is an empty array if no attachments exist. Supported only in version 2612W1.
	InputFiles []*DescribeAgentTaskResponseBodyTasksInputFiles `json:"InputFiles,omitempty" xml:"InputFiles,omitempty" type:"Repeated"`
	// The ID of the mobile node.
	//
	// example:
	//
	// acp-anzzuho371azi44xr
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The reason for the task status.
	//
	// example:
	//
	// The task is completed
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The time when the task was created, in ISO 8601 format.
	//
	// example:
	//
	// 2026-04-13T17:42:19Z
	RunningAt *string `json:"RunningAt,omitempty" xml:"RunningAt,omitempty"`
	// The number of executed steps.
	//
	// example:
	//
	// 30
	Steps *string `json:"Steps,omitempty" xml:"Steps,omitempty"`
	// The digest text of the task, with a maximum of 25 characters.
	//
	// example:
	//
	// Download DingTalk
	TaskDigest *string `json:"TaskDigest,omitempty" xml:"TaskDigest,omitempty"`
	// The time consumed by the task. This field is returned only when CurrentStatus is FAILED or COMPLETED.
	//
	// example:
	//
	// 50
	TaskDuration *string `json:"TaskDuration,omitempty" xml:"TaskDuration,omitempty"`
	// The globally unique task ID.
	//
	// example:
	//
	// t-imr0fufqd7cle****
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The task result (desired state) of the node. This field is returned only when CurrentStatus is COMPLETED or FAILED.
	//
	// example:
	//
	// DingTalk downloaded successfully
	TaskResult *string `json:"TaskResult,omitempty" xml:"TaskResult,omitempty"`
	// The user instruction in natural language based on which the agent performs operations.
	//
	// example:
	//
	// Download DingTalk from the app store
	UserPrompt *string `json:"UserPrompt,omitempty" xml:"UserPrompt,omitempty"`
}

func (s DescribeAgentTaskResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s DescribeAgentTaskResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *DescribeAgentTaskResponseBodyTasks) GetAgentId() *string {
	return s.AgentId
}

func (s *DescribeAgentTaskResponseBodyTasks) GetArtifactCount() *int32 {
	return s.ArtifactCount
}

func (s *DescribeAgentTaskResponseBodyTasks) GetArtifacts() []*DescribeAgentTaskResponseBodyTasksArtifacts {
	return s.Artifacts
}

func (s *DescribeAgentTaskResponseBodyTasks) GetCurrentStatus() *string {
	return s.CurrentStatus
}

func (s *DescribeAgentTaskResponseBodyTasks) GetDigestSource() *string {
	return s.DigestSource
}

func (s *DescribeAgentTaskResponseBodyTasks) GetFailedReason() *string {
	return s.FailedReason
}

func (s *DescribeAgentTaskResponseBodyTasks) GetInputFiles() []*DescribeAgentTaskResponseBodyTasksInputFiles {
	return s.InputFiles
}

func (s *DescribeAgentTaskResponseBodyTasks) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeAgentTaskResponseBodyTasks) GetReason() *string {
	return s.Reason
}

func (s *DescribeAgentTaskResponseBodyTasks) GetRunningAt() *string {
	return s.RunningAt
}

func (s *DescribeAgentTaskResponseBodyTasks) GetSteps() *string {
	return s.Steps
}

func (s *DescribeAgentTaskResponseBodyTasks) GetTaskDigest() *string {
	return s.TaskDigest
}

func (s *DescribeAgentTaskResponseBodyTasks) GetTaskDuration() *string {
	return s.TaskDuration
}

func (s *DescribeAgentTaskResponseBodyTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeAgentTaskResponseBodyTasks) GetTaskResult() *string {
	return s.TaskResult
}

func (s *DescribeAgentTaskResponseBodyTasks) GetUserPrompt() *string {
	return s.UserPrompt
}

func (s *DescribeAgentTaskResponseBodyTasks) SetAgentId(v string) *DescribeAgentTaskResponseBodyTasks {
	s.AgentId = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetArtifactCount(v int32) *DescribeAgentTaskResponseBodyTasks {
	s.ArtifactCount = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetArtifacts(v []*DescribeAgentTaskResponseBodyTasksArtifacts) *DescribeAgentTaskResponseBodyTasks {
	s.Artifacts = v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetCurrentStatus(v string) *DescribeAgentTaskResponseBodyTasks {
	s.CurrentStatus = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetDigestSource(v string) *DescribeAgentTaskResponseBodyTasks {
	s.DigestSource = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetFailedReason(v string) *DescribeAgentTaskResponseBodyTasks {
	s.FailedReason = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetInputFiles(v []*DescribeAgentTaskResponseBodyTasksInputFiles) *DescribeAgentTaskResponseBodyTasks {
	s.InputFiles = v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetInstanceId(v string) *DescribeAgentTaskResponseBodyTasks {
	s.InstanceId = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetReason(v string) *DescribeAgentTaskResponseBodyTasks {
	s.Reason = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetRunningAt(v string) *DescribeAgentTaskResponseBodyTasks {
	s.RunningAt = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetSteps(v string) *DescribeAgentTaskResponseBodyTasks {
	s.Steps = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetTaskDigest(v string) *DescribeAgentTaskResponseBodyTasks {
	s.TaskDigest = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetTaskDuration(v string) *DescribeAgentTaskResponseBodyTasks {
	s.TaskDuration = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetTaskId(v string) *DescribeAgentTaskResponseBodyTasks {
	s.TaskId = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetTaskResult(v string) *DescribeAgentTaskResponseBodyTasks {
	s.TaskResult = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) SetUserPrompt(v string) *DescribeAgentTaskResponseBodyTasks {
	s.UserPrompt = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasks) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.InputFiles != nil {
		for _, item := range s.InputFiles {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeAgentTaskResponseBodyTasksArtifacts struct {
	// The MIME type.
	//
	// example:
	//
	// image/png
	ContentType *string `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	// The OSS presigned download URL.
	//
	// example:
	//
	// https://bucket.oss-cn-hangzhou.aliyuncs.com/...
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The name of the file.
	//
	// example:
	//
	// screenshot.png
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The size of the file, in bytes.
	//
	// example:
	//
	// 1024
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The destination type of the artifact. Valid values: OSS, CLOUD_PHONE_LOCAL, and OSSFS_MOUNT. This field helps the frontend distinguish downloadable OSS artifacts from local or ossfs artifacts that only return device paths. Supported only in version 2612W1.
	//
	// example:
	//
	// CLOUD_PHONE_LOCAL
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The time when the artifact was uploaded, in ISO 8601 format.
	//
	// example:
	//
	// 2026-08-05T10:00:00+08:00
	UpdatedTime *string `json:"UpdatedTime,omitempty" xml:"UpdatedTime,omitempty"`
	// The actual address of the artifact. For OSS destinations, it returns the full OSS URI (oss://bucket/key). For CLOUD_PHONE_LOCAL or OSSFS_MOUNT destinations, it returns the absolute file path on the device and does not return DownloadUrl. Supported only in version 2612W1.
	//
	// example:
	//
	// oss://demo-bucket/tasks/task-1/output.pptx
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s DescribeAgentTaskResponseBodyTasksArtifacts) String() string {
	return dara.Prettify(s)
}

func (s DescribeAgentTaskResponseBodyTasksArtifacts) GoString() string {
	return s.String()
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetContentType() *string {
	return s.ContentType
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetName() *string {
	return s.Name
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetSize() *int64 {
	return s.Size
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetStorageType() *string {
	return s.StorageType
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetUpdatedTime() *string {
	return s.UpdatedTime
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) GetUri() *string {
	return s.Uri
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetContentType(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.ContentType = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetDownloadUrl(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.DownloadUrl = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetName(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.Name = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetSize(v int64) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.Size = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetStorageType(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.StorageType = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetUpdatedTime(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.UpdatedTime = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) SetUri(v string) *DescribeAgentTaskResponseBodyTasksArtifacts {
	s.Uri = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksArtifacts) Validate() error {
	return dara.Validate(s)
}

type DescribeAgentTaskResponseBodyTasksInputFiles struct {
	// The name of the OSS bucket. This field is not returned for device attachments.
	//
	// example:
	//
	// aic-task-input-hangzhou
	Bucket *string `json:"Bucket,omitempty" xml:"Bucket,omitempty"`
	// The freshly signed OSS GET download URL with an expiration time, issued by the control plane. This field is not returned for device attachments or when the signing process fails.
	//
	// example:
	//
	// https://aic-task-input-hangzhou.oss-cn-hangzhou.aliyuncs.com/...?x-oss-signature=...
	DownloadUrl *string `json:"DownloadUrl,omitempty" xml:"DownloadUrl,omitempty"`
	// The display name of the attachment. It is provided by the frontend or derived by the control plane from the last segment of the address.
	//
	// example:
	//
	// test-photo.png
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The key of the OSS object (the pure key after URL decoding). This field is not returned for device attachments.
	//
	// example:
	//
	// 1234567890123456/task-input/req-abc/photo.png
	ObjectKey *string `json:"ObjectKey,omitempty" xml:"ObjectKey,omitempty"`
	// The source type of the attachment. Valid values: OSS, CLOUD_PHONE_LOCAL, and OSSFS_MOUNT.
	//
	// example:
	//
	// OSS
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The ownership type of the attachment. Valid values: platform (attachments uploaded and managed by the platform, where DownloadUrl is issued by the system) and user (attachments provided by the caller, echoed as-is without DownloadUrl).
	//
	// example:
	//
	// platform
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
	// The address of the attachment. For OSS destinations, it returns oss://bucket/objectKey. For CLOUD_PHONE_LOCAL or OSSFS_MOUNT destinations, it returns the absolute path on the device.
	//
	// example:
	//
	// oss://aic-task-input-hangzhou/1234567890123456/task-input/req-abc/photo.png
	Uri *string `json:"Uri,omitempty" xml:"Uri,omitempty"`
}

func (s DescribeAgentTaskResponseBodyTasksInputFiles) String() string {
	return dara.Prettify(s)
}

func (s DescribeAgentTaskResponseBodyTasksInputFiles) GoString() string {
	return s.String()
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetBucket() *string {
	return s.Bucket
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetDownloadUrl() *string {
	return s.DownloadUrl
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetName() *string {
	return s.Name
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetObjectKey() *string {
	return s.ObjectKey
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetSourceType() *string {
	return s.SourceType
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetType() *string {
	return s.Type
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) GetUri() *string {
	return s.Uri
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetBucket(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.Bucket = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetDownloadUrl(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.DownloadUrl = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetName(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.Name = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetObjectKey(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.ObjectKey = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetSourceType(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.SourceType = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetType(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.Type = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) SetUri(v string) *DescribeAgentTaskResponseBodyTasksInputFiles {
	s.Uri = &v
	return s
}

func (s *DescribeAgentTaskResponseBodyTasksInputFiles) Validate() error {
	return dara.Validate(s)
}
