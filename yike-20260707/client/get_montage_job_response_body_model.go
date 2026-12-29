// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMontageJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMontageJob(v *GetMontageJobResponseBodyMontageJob) *GetMontageJobResponseBody
	GetMontageJob() *GetMontageJobResponseBodyMontageJob
	SetRequestId(v string) *GetMontageJobResponseBody
	GetRequestId() *string
}

type GetMontageJobResponseBody struct {
	// The intelligent video montage task information.
	MontageJob *GetMontageJobResponseBodyMontageJob `json:"MontageJob,omitempty" xml:"MontageJob,omitempty" type:"Struct"`
	// Id of the request
	//
	// example:
	//
	// 07F3****BD42
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetMontageJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMontageJobResponseBody) GoString() string {
	return s.String()
}

func (s *GetMontageJobResponseBody) GetMontageJob() *GetMontageJobResponseBodyMontageJob {
	return s.MontageJob
}

func (s *GetMontageJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMontageJobResponseBody) SetMontageJob(v *GetMontageJobResponseBodyMontageJob) *GetMontageJobResponseBody {
	s.MontageJob = v
	return s
}

func (s *GetMontageJobResponseBody) SetRequestId(v string) *GetMontageJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMontageJobResponseBody) Validate() error {
	if s.MontageJob != nil {
		if err := s.MontageJob.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMontageJobResponseBodyMontageJob struct {
	// The ID of the parent montage task.
	//
	// example:
	//
	// montage_7a91****b5c6
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the editing project.
	//
	// example:
	//
	// 6f2d****42aa
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The list of final videos. The value is a JSON array string that contains fields such as Url, MediaId, and Duration. The duration is measured in seconds.
	//
	// example:
	//
	// [{"MediaId":"92e2****23d2","Url":"https://example.com/montage/output.mp4","Duration":30}]
	ResultUrls *string `json:"ResultUrls,omitempty" xml:"ResultUrls,omitempty"`
	// The current stage of the task. Valid values: ShotsScript, MaterialSupplement, EditAssemble, and Completed.
	//
	// example:
	//
	// Completed
	Stage *string `json:"Stage,omitempty" xml:"Stage,omitempty"`
	// The status of the task. Valid values: Queued, Running, Succeeded, and Failed.
	//
	// example:
	//
	// Succeeded
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The list of timelines returned when only timelines are output. The value is a JSON array string that contains fields such as TimelineId and DownloadURL.
	//
	// example:
	//
	// [{"TimelineId":"92c5****20ab","DownloadURL":"https://example.com/montage/timeline.json"}]
	Timelines *string `json:"Timelines,omitempty" xml:"Timelines,omitempty"`
}

func (s GetMontageJobResponseBodyMontageJob) String() string {
	return dara.Prettify(s)
}

func (s GetMontageJobResponseBodyMontageJob) GoString() string {
	return s.String()
}

func (s *GetMontageJobResponseBodyMontageJob) GetJobId() *string {
	return s.JobId
}

func (s *GetMontageJobResponseBodyMontageJob) GetProjectId() *string {
	return s.ProjectId
}

func (s *GetMontageJobResponseBodyMontageJob) GetResultUrls() *string {
	return s.ResultUrls
}

func (s *GetMontageJobResponseBodyMontageJob) GetStage() *string {
	return s.Stage
}

func (s *GetMontageJobResponseBodyMontageJob) GetStatus() *string {
	return s.Status
}

func (s *GetMontageJobResponseBodyMontageJob) GetTimelines() *string {
	return s.Timelines
}

func (s *GetMontageJobResponseBodyMontageJob) SetJobId(v string) *GetMontageJobResponseBodyMontageJob {
	s.JobId = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) SetProjectId(v string) *GetMontageJobResponseBodyMontageJob {
	s.ProjectId = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) SetResultUrls(v string) *GetMontageJobResponseBodyMontageJob {
	s.ResultUrls = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) SetStage(v string) *GetMontageJobResponseBodyMontageJob {
	s.Stage = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) SetStatus(v string) *GetMontageJobResponseBodyMontageJob {
	s.Status = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) SetTimelines(v string) *GetMontageJobResponseBodyMontageJob {
	s.Timelines = &v
	return s
}

func (s *GetMontageJobResponseBodyMontageJob) Validate() error {
	return dara.Validate(s)
}
