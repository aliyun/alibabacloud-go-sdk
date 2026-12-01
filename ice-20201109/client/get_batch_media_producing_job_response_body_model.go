// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBatchMediaProducingJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEditingBatchJob(v *GetBatchMediaProducingJobResponseBodyEditingBatchJob) *GetBatchMediaProducingJobResponseBody
	GetEditingBatchJob() *GetBatchMediaProducingJobResponseBodyEditingBatchJob
	SetRequestId(v string) *GetBatchMediaProducingJobResponseBody
	GetRequestId() *string
}

type GetBatchMediaProducingJobResponseBody struct {
	// The batch intelligent one-click video production task information.
	EditingBatchJob *GetBatchMediaProducingJobResponseBodyEditingBatchJob `json:"EditingBatchJob,omitempty" xml:"EditingBatchJob,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// ****36-3C1E-4417-BDB2-1E034F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetBatchMediaProducingJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetBatchMediaProducingJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetBatchMediaProducingJobResponseBody) GetEditingBatchJob() *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	return s.EditingBatchJob
}

func (s *GetBatchMediaProducingJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetBatchMediaProducingJobResponseBody) SetEditingBatchJob(v *GetBatchMediaProducingJobResponseBodyEditingBatchJob) *GetBatchMediaProducingJobResponseBody {
	s.EditingBatchJob = v
	return s
}

func (s *GetBatchMediaProducingJobResponseBody) SetRequestId(v string) *GetBatchMediaProducingJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBody) Validate() error {
	if s.EditingBatchJob != nil {
		if err := s.EditingBatchJob.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetBatchMediaProducingJobResponseBodyEditingBatchJob struct {
	// The time when the task was completed. The time is displayed in UTC.
	//
	// Format: "YYYY-MM-DD\"T\"hh:mm:ss\"Z\"".
	//
	// example:
	//
	// 2024-06-13T08:57:07Z
	CompleteTime *string `json:"CompleteTime,omitempty" xml:"CompleteTime,omitempty"`
	// The time when the task was created. The time is displayed in UTC.
	//
	// example:
	//
	// 2024-06-13T08:47:07Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The editing-related configuration. For more information about the structure, see [EditingConfig](~~2692547#1be9bba03b7qu~~).
	//
	// example:
	//
	// {
	//
	//   "MediaConfig": {
	//
	//       "Volume": 0
	//
	//   },
	//
	//   "SpeechConfig": {
	//
	//       "Volume": 1
	//
	//   },
	//
	//  "BackgroundMusicConfig": {
	//
	//       "Volume": 0.3
	//
	//   }
	//
	// }
	EditingConfig *string `json:"EditingConfig,omitempty" xml:"EditingConfig,omitempty"`
	// The extended information. Field details:
	//
	// - ErrorCode: the error code of the main task
	//
	// - ErrorMessage: the error message of the main task
	//
	// example:
	//
	// {
	//
	// 	"ErrorCode": "InvalidMaterial.NotFound",
	//
	// 	"ErrorMessage": "The specified clips id not found:[\"****30d0b5e871eebb2ff7f6c75a****\"]"
	//
	// }
	Extend *string `json:"Extend,omitempty" xml:"Extend,omitempty"`
	// The additional input.
	//
	// - If JobType is set to Smart_Mix_Timeline_Organize or Screen_Media_Highlights_Timeline_Organize, the additional input is the media selection result.
	//
	// - If JobType is set to Scene_Batch_Editing, the additional input is the list of editing project IDs.
	//
	// example:
	//
	// ["****7cc47fe04eaa81bd853acb6a****", "****04eaa7cc47fe81bd853acb6a****"]
	ExtendInput *string `json:"ExtendInput,omitempty" xml:"ExtendInput,omitempty"`
	// The additional output.
	//
	// - If JobType is set to Smart_Mix_Media_Select or Screen_Media_Highlights_Media_Select, the media selection result is additionally returned.
	//
	// example:
	//
	// {
	//
	// 	"textMatchMediaOutputList": [{
	//
	// 		"textMatchMediaSentenceOutputList": [{
	//
	// 				"duration": 3.366667,
	//
	// 				"matchClipList": [{
	//
	// 					"clipId": "null-2",
	//
	// 					"endTime": 11.16,
	//
	// 					"mediaId": "****a0900f5071efbf1ce7e6c66a****",
	//
	// 					"score": -0.253,
	//
	// 					"startTime": 8.04
	//
	// 				}],
	//
	// 				"text": "A new box of fresh horses has been opened in the nearby shopping mall.",
	//
	// 				"textId": "0"
	//
	// 			},
	//
	// 			{
	//
	// 				"duration": 1.566667,
	//
	// 				"matchClipList": [{
	//
	// 					"clipId": "null-1",
	//
	// 					"endTime": 1.54,
	//
	// 					"mediaId": "****a0900f5071efbf1ce7e6c66a****",
	//
	// 					"score": -0.2326,
	//
	// 					"startTime": 0
	//
	// 				}],
	//
	// 				"text": "Today is the first day of opening",
	//
	// 				"textId": "0"
	//
	// 			}
	//
	// 		]
	//
	// 	}]
	//
	// }
	ExtendOutput *string `json:"ExtendOutput,omitempty" xml:"ExtendOutput,omitempty"`
	// The user synthesis output configuration. For more information about the structure, see [InputConfig](~~2692547#2faed1559549n~~).
	//
	// example:
	//
	// {
	//
	//   "MediaGroupArray": [{
	//
	//       "GroupName": "MediaGroup1",
	//
	//       "MediaArray": [
	//
	//         "****9d46c886b45481030f6e****",
	//
	//         "****6c886b4549d481030f6e****" ]
	//
	//     }, {
	//
	//       "GroupName": "MediaGroup2",
	//
	//       "MediaArray": [
	//
	//         "****d46c886810b454930f6e****",
	//
	//         "****4549d886810b46c30f6e****" ]
	//
	//   }],
	//
	//   "TitleArray": [
	//
	//       "Huilongguan Box Ma Xiansheng Opened",
	//
	//       "Box of Ma Xiansheng has opened" ],
	//
	//   "SpeechTextArray": [
	//
	//       "A new box of fresh horses has been opened in a nearby shopping mall. Today is the first day of opening."
	//
	//       "There are a lot of people in the shopping mall. Snacks and drinks are relatively cheap. Come and have a look." ]
	//
	// }
	InputConfig *string `json:"InputConfig,omitempty" xml:"InputConfig,omitempty"`
	// The task ID.
	//
	// example:
	//
	// ****b6b2750d4308892ac3330238****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The task type. Valid values:
	//
	// - Script: scripted automatic video production
	//
	// - Smart_Mix: intelligent image and text matching video production
	//
	// - Sports_Highlights: sports event highlights video production
	//
	// - Screen_Media_Highlights: high-energy mashup video production
	//
	// - Smart_Mix_Media_Select: intelligent matching - media selection
	//
	// - Smart_Mix_Timeline_Organize: intelligent matching - timeline arrangement
	//
	// - Screen_Media_Highlights_Media_Select: high-energy mashup - media selection
	//
	// - Screen_Media_Highlights_Timeline_Organize: high-energy mashup - timeline arrangement
	//
	// - Scene_Batch_Editing: multi-timeline batch synthesis
	//
	// example:
	//
	// Script
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The time when the task was modified. The time is displayed in UTC.
	//
	// Format: "YYYY-MM-DD\"T\"hh:mm:ss\"Z\"".
	//
	// example:
	//
	// 2024-06-13T08:57:07Z
	ModifiedTime *string `json:"ModifiedTime,omitempty" xml:"ModifiedTime,omitempty"`
	// The output configuration. For more information about the structure, see [OutputConfig](~~2692547#447b928fcbuoa~~).
	//
	// example:
	//
	// {
	//
	//   "MediaURL": "http://xxx.oss-cn-shanghai.aliyuncs.com/xxx_{index}.mp4",
	//
	//   "Count": 20,
	//
	//   "MaxDuration": 15,
	//
	//   "Width": 1080,
	//
	//   "Height": 1920,
	//
	//   "Video": {"Crf": 27}
	//
	// }
	OutputConfig *string `json:"OutputConfig,omitempty" xml:"OutputConfig,omitempty"`
	// The task status. Valid values:
	//
	// - Init: initialized
	//
	// - Processing: processing
	//
	// - Finished: finished
	//
	// example:
	//
	// Finished
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of one-click video production subtasks.
	SubJobList []*GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList `json:"SubJobList,omitempty" xml:"SubJobList,omitempty" type:"Repeated"`
	// The user business and callback configurations. For more information about the structure, see [UserData](~~357745#section-urj-v3f-0s1~~).
	//
	// example:
	//
	// {"NotifyAddress":"http://xx.xx.xxx"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s GetBatchMediaProducingJobResponseBodyEditingBatchJob) String() string {
	return dara.Prettify(s)
}

func (s GetBatchMediaProducingJobResponseBodyEditingBatchJob) GoString() string {
	return s.String()
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetCompleteTime() *string {
	return s.CompleteTime
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetEditingConfig() *string {
	return s.EditingConfig
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetExtend() *string {
	return s.Extend
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetExtendInput() *string {
	return s.ExtendInput
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetExtendOutput() *string {
	return s.ExtendOutput
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetInputConfig() *string {
	return s.InputConfig
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetJobId() *string {
	return s.JobId
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetJobType() *string {
	return s.JobType
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetModifiedTime() *string {
	return s.ModifiedTime
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetOutputConfig() *string {
	return s.OutputConfig
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetStatus() *string {
	return s.Status
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetSubJobList() []*GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	return s.SubJobList
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) GetUserData() *string {
	return s.UserData
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetCompleteTime(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.CompleteTime = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetCreateTime(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.CreateTime = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetEditingConfig(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.EditingConfig = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetExtend(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.Extend = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetExtendInput(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.ExtendInput = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetExtendOutput(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.ExtendOutput = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetInputConfig(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.InputConfig = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetJobId(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.JobId = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetJobType(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.JobType = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetModifiedTime(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.ModifiedTime = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetOutputConfig(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.OutputConfig = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetStatus(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.Status = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetSubJobList(v []*GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.SubJobList = v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) SetUserData(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJob {
	s.UserData = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJob) Validate() error {
	if s.SubJobList != nil {
		for _, item := range s.SubJobList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList struct {
	// The duration of the produced video. Unit: seconds.
	//
	// example:
	//
	// 24.5
	Duration *float32 `json:"Duration,omitempty" xml:"Duration,omitempty"`
	// The error code returned when the subtask fails. This parameter is not returned if the subtask is successful.
	//
	// example:
	//
	// InvalidMaterial.NotFound
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// The error message returned when the subtask fails. This parameter is not returned if the subtask is successful.
	//
	// example:
	//
	// The specified clips id not found:["****30d0b5e871eebb2ff7f6c75a****"]
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The subtask ID.
	//
	// example:
	//
	// ****8e81933d44e3ae69e2f81485****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the produced media asset.
	//
	// example:
	//
	// ****1470b11171ee9d19e7e6c66a****
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The URL of the output video file.
	//
	// example:
	//
	// http:/xxx.oss-cn-shanghai.aliyuncs.com/xxx_0.mp4
	MediaURL *string `json:"MediaURL,omitempty" xml:"MediaURL,omitempty"`
	// The ID of the cloud editing project.
	//
	// example:
	//
	// ****7cc47fe04eaa81bd853acb6a****
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The subtask status. Valid values:
	//
	// - Init: initialized
	//
	// - Processing: processing
	//
	// - Success: successful
	//
	// - Failed: failed
	//
	// example:
	//
	// Success
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) String() string {
	return dara.Prettify(s)
}

func (s GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GoString() string {
	return s.String()
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetDuration() *float32 {
	return s.Duration
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetJobId() *string {
	return s.JobId
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetMediaId() *string {
	return s.MediaId
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetMediaURL() *string {
	return s.MediaURL
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetProjectId() *string {
	return s.ProjectId
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) GetStatus() *string {
	return s.Status
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetDuration(v float32) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.Duration = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetErrorCode(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.ErrorCode = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetErrorMessage(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.ErrorMessage = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetJobId(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.JobId = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetMediaId(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.MediaId = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetMediaURL(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.MediaURL = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetProjectId(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.ProjectId = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) SetStatus(v string) *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList {
	s.Status = &v
	return s
}

func (s *GetBatchMediaProducingJobResponseBodyEditingBatchJobSubJobList) Validate() error {
	return dara.Validate(s)
}
