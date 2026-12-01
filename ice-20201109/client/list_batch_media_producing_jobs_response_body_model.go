// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListBatchMediaProducingJobsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEditingBatchJobList(v []*ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) *ListBatchMediaProducingJobsResponseBody
	GetEditingBatchJobList() []*ListBatchMediaProducingJobsResponseBodyEditingBatchJobList
	SetMaxResults(v int32) *ListBatchMediaProducingJobsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListBatchMediaProducingJobsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListBatchMediaProducingJobsResponseBody
	GetRequestId() *string
}

type ListBatchMediaProducingJobsResponseBody struct {
	// The list of one-click video production jobs.
	EditingBatchJobList []*ListBatchMediaProducingJobsResponseBodyEditingBatchJobList `json:"EditingBatchJobList,omitempty" xml:"EditingBatchJobList,omitempty" type:"Repeated"`
	// The number of entries per page. Maximum value: 100.
	//
	// Default value: 10.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination token for the next query.
	//
	// example:
	//
	// 8EqYpQbZ6Eh7+Zz8DxVYoQ==
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// ******3B-0E1A-586A-AC29-742247******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListBatchMediaProducingJobsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListBatchMediaProducingJobsResponseBody) GoString() string {
	return s.String()
}

func (s *ListBatchMediaProducingJobsResponseBody) GetEditingBatchJobList() []*ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	return s.EditingBatchJobList
}

func (s *ListBatchMediaProducingJobsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListBatchMediaProducingJobsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListBatchMediaProducingJobsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListBatchMediaProducingJobsResponseBody) SetEditingBatchJobList(v []*ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) *ListBatchMediaProducingJobsResponseBody {
	s.EditingBatchJobList = v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBody) SetMaxResults(v int32) *ListBatchMediaProducingJobsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBody) SetNextToken(v string) *ListBatchMediaProducingJobsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBody) SetRequestId(v string) *ListBatchMediaProducingJobsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBody) Validate() error {
	if s.EditingBatchJobList != nil {
		for _, item := range s.EditingBatchJobList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListBatchMediaProducingJobsResponseBodyEditingBatchJobList struct {
	// The completion time. Format: <i>yyyy-MM-dd</i>T<i>HH:mm:ss</i>Z (UTC).
	//
	// example:
	//
	// 2023-06-09T06:38:09Z
	CompleteTime *string `json:"CompleteTime,omitempty" xml:"CompleteTime,omitempty"`
	// The creation time. The time is displayed in UTC.
	//
	// example:
	//
	// 2023-06-09T06:36:48Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The editing configurations. For more information about the structure, see [EditingConfig](~~2692547#1be9bba03b7qu~~).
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
	// The extended information of the job.
	//
	// example:
	//
	// {}
	Extend *string `json:"Extend,omitempty" xml:"Extend,omitempty"`
	// The input configuration for user synthesis.
	//
	// example:
	//
	// {
	//
	//   "MediaGroupArray": [{
	//
	//       "MediaArray": [
	//
	//         "****9d46c886b45481030f6e****",
	//
	//         "****6c886b4549d481030f6e****" ]
	//
	//     }, {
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
	//       "Hema Fresh in Huilongguan is now open"],
	//
	//   "SpeechTextArray": [
	//
	//       "A new Hema Fresh store has opened in the nearby mall, and today is its first day of business"]
	//
	// }
	InputConfig *string `json:"InputConfig,omitempty" xml:"InputConfig,omitempty"`
	// The ID of the one-click video production job.
	//
	// example:
	//
	// ******7ecbee4c6d9b8474498e******
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The job type.
	//
	// example:
	//
	// Script
	JobType *string `json:"JobType,omitempty" xml:"JobType,omitempty"`
	// The last modification time. The time follows the ISO 8601 standard and is displayed in UTC (ending with Z).
	//
	// example:
	//
	// 2023-06-09T06:37:58Z
	ModifiedTime *string `json:"ModifiedTime,omitempty" xml:"ModifiedTime,omitempty"`
	// The output configurations. For more information about the structure, see [OutputConfig](~~2692547#447b928fcbuoa~~).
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
	// The job status.
	//
	// example:
	//
	// Finished
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The custom settings in JSON format. The maximum length is 512 bytes. You can configure a [custom callback URL](~~451631#section-fbd-xz2-xum~~).
	//
	// example:
	//
	// {"NotifyAddress":"http://xx.xx.xxx"}, {"NotifyAddress":"https://xx.xx.xxx"}, or {"NotifyAddress":"ice-callback-demo"}
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) String() string {
	return dara.Prettify(s)
}

func (s ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GoString() string {
	return s.String()
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetCompleteTime() *string {
	return s.CompleteTime
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetEditingConfig() *string {
	return s.EditingConfig
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetExtend() *string {
	return s.Extend
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetInputConfig() *string {
	return s.InputConfig
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetJobId() *string {
	return s.JobId
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetJobType() *string {
	return s.JobType
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetModifiedTime() *string {
	return s.ModifiedTime
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetOutputConfig() *string {
	return s.OutputConfig
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetStatus() *string {
	return s.Status
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) GetUserData() *string {
	return s.UserData
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetCompleteTime(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.CompleteTime = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetCreateTime(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.CreateTime = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetEditingConfig(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.EditingConfig = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetExtend(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.Extend = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetInputConfig(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.InputConfig = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetJobId(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.JobId = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetJobType(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.JobType = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetModifiedTime(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.ModifiedTime = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetOutputConfig(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.OutputConfig = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetStatus(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.Status = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) SetUserData(v string) *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList {
	s.UserData = &v
	return s
}

func (s *ListBatchMediaProducingJobsResponseBodyEditingBatchJobList) Validate() error {
	return dara.Validate(s)
}
