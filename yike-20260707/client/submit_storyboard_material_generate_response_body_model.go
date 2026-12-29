// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardMaterialGenerateResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*SubmitStoryboardMaterialGenerateResponseBodyArtifacts) *SubmitStoryboardMaterialGenerateResponseBody
	GetArtifacts() []*SubmitStoryboardMaterialGenerateResponseBodyArtifacts
	SetJobId(v string) *SubmitStoryboardMaterialGenerateResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitStoryboardMaterialGenerateResponseBody
	GetRequestId() *string
}

type SubmitStoryboardMaterialGenerateResponseBody struct {
	// The list of artifacts.
	//
	// example:
	//
	// [{
	//
	// "name":"inf"
	//
	// }]
	Artifacts []*SubmitStoryboardMaterialGenerateResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// batch_cc3434b015734059
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A1570B-1F60-5A60-8864-E45E1990B315
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitStoryboardMaterialGenerateResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardMaterialGenerateResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) GetArtifacts() []*SubmitStoryboardMaterialGenerateResponseBodyArtifacts {
	return s.Artifacts
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) SetArtifacts(v []*SubmitStoryboardMaterialGenerateResponseBodyArtifacts) *SubmitStoryboardMaterialGenerateResponseBody {
	s.Artifacts = v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) SetJobId(v string) *SubmitStoryboardMaterialGenerateResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) SetRequestId(v string) *SubmitStoryboardMaterialGenerateResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBody) Validate() error {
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

type SubmitStoryboardMaterialGenerateResponseBodyArtifacts struct {
	// The artifact ID, which is the media asset ID obtained after registration.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The artifact name. The name of the same artifact must remain consistent across consecutive calls.
	//
	// example:
	//
	// test_00x
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The artifact status. Valid values: generating, completed, failed.
	//
	// example:
	//
	// generating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asset type. Valid values: image, audio, video, document, mainBody, editing.
	//
	// example:
	//
	// image
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitStoryboardMaterialGenerateResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardMaterialGenerateResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) SetAssetId(v string) *SubmitStoryboardMaterialGenerateResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) SetName(v string) *SubmitStoryboardMaterialGenerateResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) SetStatus(v string) *SubmitStoryboardMaterialGenerateResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) SetType(v string) *SubmitStoryboardMaterialGenerateResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}
