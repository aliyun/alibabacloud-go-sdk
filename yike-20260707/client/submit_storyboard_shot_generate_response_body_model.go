// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardShotGenerateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*SubmitStoryboardShotGenerateResponseBodyArtifacts) *SubmitStoryboardShotGenerateResponseBody
	GetArtifacts() []*SubmitStoryboardShotGenerateResponseBodyArtifacts
	SetJobId(v string) *SubmitStoryboardShotGenerateResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitStoryboardShotGenerateResponseBody
	GetRequestId() *string
}

type SubmitStoryboardShotGenerateResponseBody struct {
	// The list of output assets.
	//
	// example:
	//
	// [{"Status":"generating", "Type": "video", "Name": "shot_02"}]
	Artifacts []*SubmitStoryboardShotGenerateResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// batch_cf547e0d29a94b5f
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A1A984-B0BB-5E82-BEF5-C3D137B80A9C
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitStoryboardShotGenerateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardShotGenerateResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardShotGenerateResponseBody) GetArtifacts() []*SubmitStoryboardShotGenerateResponseBodyArtifacts {
	return s.Artifacts
}

func (s *SubmitStoryboardShotGenerateResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitStoryboardShotGenerateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitStoryboardShotGenerateResponseBody) SetArtifacts(v []*SubmitStoryboardShotGenerateResponseBodyArtifacts) *SubmitStoryboardShotGenerateResponseBody {
	s.Artifacts = v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBody) SetJobId(v string) *SubmitStoryboardShotGenerateResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBody) SetRequestId(v string) *SubmitStoryboardShotGenerateResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBody) Validate() error {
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

type SubmitStoryboardShotGenerateResponseBodyArtifacts struct {
	// The asset ID, which is the media asset ID obtained after registration.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The asset name. The name of the same asset must remain consistent across consecutive calls.
	//
	// example:
	//
	// test_00x
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The asset status. Valid values: generating, completed, and failed.
	//
	// example:
	//
	// completed
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type. Valid values: image, audio, video, document, mainBody, and editing.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitStoryboardShotGenerateResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardShotGenerateResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) SetAssetId(v string) *SubmitStoryboardShotGenerateResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) SetName(v string) *SubmitStoryboardShotGenerateResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) SetStatus(v string) *SubmitStoryboardShotGenerateResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) SetType(v string) *SubmitStoryboardShotGenerateResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}
