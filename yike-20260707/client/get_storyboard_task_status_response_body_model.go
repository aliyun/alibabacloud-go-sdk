// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetStoryboardTaskStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*GetStoryboardTaskStatusResponseBodyArtifacts) *GetStoryboardTaskStatusResponseBody
	GetArtifacts() []*GetStoryboardTaskStatusResponseBodyArtifacts
	SetJobId(v string) *GetStoryboardTaskStatusResponseBody
	GetJobId() *string
	SetRequestId(v string) *GetStoryboardTaskStatusResponseBody
	GetRequestId() *string
	SetTasks(v []*GetStoryboardTaskStatusResponseBodyTasks) *GetStoryboardTaskStatusResponseBody
	GetTasks() []*GetStoryboardTaskStatusResponseBodyTasks
}

type GetStoryboardTaskStatusResponseBody struct {
	// The output assets.
	//
	// example:
	//
	// [
	//
	//   {
	//
	//     "Status": "failed",
	//
	//     "Type\"": "video",
	//
	//     "Name": "shot_001"
	//
	//   }
	//
	// ]
	Artifacts []*GetStoryboardTaskStatusResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// 8b3ea93b38634ac1a8eca40029a10f94
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A11E66-8738-5FA9-825A-31033C5B394C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The task list.
	//
	// example:
	//
	// [{
	//
	//   "SimpleTask": []
	//
	// }]
	Tasks []*GetStoryboardTaskStatusResponseBodyTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Repeated"`
}

func (s GetStoryboardTaskStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardTaskStatusResponseBody) GoString() string {
	return s.String()
}

func (s *GetStoryboardTaskStatusResponseBody) GetArtifacts() []*GetStoryboardTaskStatusResponseBodyArtifacts {
	return s.Artifacts
}

func (s *GetStoryboardTaskStatusResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetStoryboardTaskStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetStoryboardTaskStatusResponseBody) GetTasks() []*GetStoryboardTaskStatusResponseBodyTasks {
	return s.Tasks
}

func (s *GetStoryboardTaskStatusResponseBody) SetArtifacts(v []*GetStoryboardTaskStatusResponseBodyArtifacts) *GetStoryboardTaskStatusResponseBody {
	s.Artifacts = v
	return s
}

func (s *GetStoryboardTaskStatusResponseBody) SetJobId(v string) *GetStoryboardTaskStatusResponseBody {
	s.JobId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBody) SetRequestId(v string) *GetStoryboardTaskStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBody) SetTasks(v []*GetStoryboardTaskStatusResponseBodyTasks) *GetStoryboardTaskStatusResponseBody {
	s.Tasks = v
	return s
}

func (s *GetStoryboardTaskStatusResponseBody) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type GetStoryboardTaskStatusResponseBodyArtifacts struct {
	// The asset ID, which is the media asset ID obtained after registration.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The asset name.
	//
	// example:
	//
	// test_pre
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The asset status.
	//
	// example:
	//
	// generating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type. Valid values: image, audio, video, document, and text.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s GetStoryboardTaskStatusResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardTaskStatusResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) SetAssetId(v string) *GetStoryboardTaskStatusResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) SetName(v string) *GetStoryboardTaskStatusResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) SetStatus(v string) *GetStoryboardTaskStatusResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) SetType(v string) *GetStoryboardTaskStatusResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}

type GetStoryboardTaskStatusResponseBodyTasks struct {
	// The batch job ID.
	//
	// example:
	//
	// 123
	BatchJobId *string `json:"BatchJobId,omitempty" xml:"BatchJobId,omitempty"`
	// The business type.
	//
	// example:
	//
	// default
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// The creation time.
	//
	// example:
	//
	// 2026-10-04T10:16:36
	CreatedAt *string `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	// The error message.
	//
	// example:
	//
	// Message does not exist.
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The task object ID.
	//
	// example:
	//
	// 130
	ObjectId *string `json:"ObjectId,omitempty" xml:"ObjectId,omitempty"`
	// The download URL of the output media asset.
	//
	// example:
	//
	// http://*****
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The pre-check status. Valid values: Success: The check passed. Failed: The check failed.
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// 8ee78060959871f1acd5e6e6c4586602
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
	// The subtype.
	//
	// example:
	//
	// webApp
	SubType *string `json:"SubType,omitempty" xml:"SubType,omitempty"`
	// The task ID.
	//
	// example:
	//
	// 96adefa2242ca97aefbd4cc1f643ea55
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2026-06-09T10:26:26
	UpdatedAt *string `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s GetStoryboardTaskStatusResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s GetStoryboardTaskStatusResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetBatchJobId() *string {
	return s.BatchJobId
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetBizType() *string {
	return s.BizType
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetObjectId() *string {
	return s.ObjectId
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetResult() *string {
	return s.Result
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetStatus() *string {
	return s.Status
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetSubType() *string {
	return s.SubType
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetBatchJobId(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.BatchJobId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetBizType(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.BizType = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetCreatedAt(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.CreatedAt = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetErrorMessage(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.ErrorMessage = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetObjectId(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.ObjectId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetResult(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.Result = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetStatus(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.Status = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetStoryboardId(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.StoryboardId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetSubType(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.SubType = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetTaskId(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.TaskId = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) SetUpdatedAt(v string) *GetStoryboardTaskStatusResponseBodyTasks {
	s.UpdatedAt = &v
	return s
}

func (s *GetStoryboardTaskStatusResponseBodyTasks) Validate() error {
	return dara.Validate(s)
}
