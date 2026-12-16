// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitVideoEnhanceJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*SubmitVideoEnhanceJobResponseBodyArtifacts) *SubmitVideoEnhanceJobResponseBody
	GetArtifacts() []*SubmitVideoEnhanceJobResponseBodyArtifacts
	SetJob(v *SubmitVideoEnhanceJobResponseBodyJob) *SubmitVideoEnhanceJobResponseBody
	GetJob() *SubmitVideoEnhanceJobResponseBodyJob
	SetJobId(v string) *SubmitVideoEnhanceJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitVideoEnhanceJobResponseBody
	GetRequestId() *string
}

type SubmitVideoEnhanceJobResponseBody struct {
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// [{}]
	Artifacts []*SubmitVideoEnhanceJobResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The task details.
	//
	// example:
	//
	// {}
	Job *SubmitVideoEnhanceJobResponseBodyJob `json:"Job,omitempty" xml:"Job,omitempty" type:"Struct"`
	// The ID of the task.
	//
	// example:
	//
	// ag_3e761e9d1140c42a1b7****
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// ****63E8B7C7-4812-46AD-0FA56029AC86****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitVideoEnhanceJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoEnhanceJobResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitVideoEnhanceJobResponseBody) GetArtifacts() []*SubmitVideoEnhanceJobResponseBodyArtifacts {
	return s.Artifacts
}

func (s *SubmitVideoEnhanceJobResponseBody) GetJob() *SubmitVideoEnhanceJobResponseBodyJob {
	return s.Job
}

func (s *SubmitVideoEnhanceJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoEnhanceJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitVideoEnhanceJobResponseBody) SetArtifacts(v []*SubmitVideoEnhanceJobResponseBodyArtifacts) *SubmitVideoEnhanceJobResponseBody {
	s.Artifacts = v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBody) SetJob(v *SubmitVideoEnhanceJobResponseBodyJob) *SubmitVideoEnhanceJobResponseBody {
	s.Job = v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBody) SetJobId(v string) *SubmitVideoEnhanceJobResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBody) SetRequestId(v string) *SubmitVideoEnhanceJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBody) Validate() error {
	if s.Artifacts != nil {
		for _, item := range s.Artifacts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Job != nil {
		if err := s.Job.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitVideoEnhanceJobResponseBodyArtifacts struct {
	// The ID of the artifact, which is the media asset ID. This parameter is returned when the artifact status is completed.
	//
	// example:
	//
	// 1980
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The name of the artifact. The name remains consistent across calls.
	//
	// example:
	//
	// test_00x
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the artifact. Valid values: generating, completed, and failed.
	//
	// example:
	//
	// generating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type. Valid value: video.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitVideoEnhanceJobResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoEnhanceJobResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) SetAssetId(v string) *SubmitVideoEnhanceJobResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) SetName(v string) *SubmitVideoEnhanceJobResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) SetStatus(v string) *SubmitVideoEnhanceJobResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) SetType(v string) *SubmitVideoEnhanceJobResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}

type SubmitVideoEnhanceJobResponseBodyJob struct {
	// The output codec. Valid values: `H264` and `H265`.
	//
	// example:
	//
	// H264
	Codec *string `json:"Codec,omitempty" xml:"Codec,omitempty"`
	// The ID of the task.
	//
	// example:
	//
	// 0123456789abcdef0123456789abcdef
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The media asset ID in Wanjing Yike.
	//
	// example:
	//
	// c77204b0b30671f1a21be7f6c5496302
	MediaId *string `json:"MediaId,omitempty" xml:"MediaId,omitempty"`
	// The enhancement model type. Valid value: `WonderVSR-Pro`. This parameter is returned only if the Model parameter is specified when the task is submitted.
	//
	// example:
	//
	// WonderVSR-Pro
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The name of the task.
	//
	// example:
	//
	// test
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the task. Valid values:
	//
	// - Init: The task is initialized.
	//
	// - Processing: The task is running.
	//
	// - Success: The task is successful.
	//
	// - Fail: The task failed.
	//
	// - Cancelled: The task is canceled.
	//
	// example:
	//
	// Processing
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The target short edge of the resolution.
	//
	// example:
	//
	// 720
	TargetShortEdge *int32 `json:"TargetShortEdge,omitempty" xml:"TargetShortEdge,omitempty"`
}

func (s SubmitVideoEnhanceJobResponseBodyJob) String() string {
	return dara.Prettify(s)
}

func (s SubmitVideoEnhanceJobResponseBodyJob) GoString() string {
	return s.String()
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetCodec() *string {
	return s.Codec
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetJobId() *string {
	return s.JobId
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetMediaId() *string {
	return s.MediaId
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetModel() *string {
	return s.Model
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetName() *string {
	return s.Name
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetStatus() *string {
	return s.Status
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) GetTargetShortEdge() *int32 {
	return s.TargetShortEdge
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetCodec(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.Codec = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetJobId(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.JobId = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetMediaId(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.MediaId = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetModel(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.Model = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetName(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.Name = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetStatus(v string) *SubmitVideoEnhanceJobResponseBodyJob {
	s.Status = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) SetTargetShortEdge(v int32) *SubmitVideoEnhanceJobResponseBodyJob {
	s.TargetShortEdge = &v
	return s
}

func (s *SubmitVideoEnhanceJobResponseBodyJob) Validate() error {
	return dara.Validate(s)
}
