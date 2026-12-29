// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardComposeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetArtifacts(v []*SubmitStoryboardComposeResponseBodyArtifacts) *SubmitStoryboardComposeResponseBody
	GetArtifacts() []*SubmitStoryboardComposeResponseBodyArtifacts
	SetJobId(v string) *SubmitStoryboardComposeResponseBody
	GetJobId() *string
	SetRequestId(v string) *SubmitStoryboardComposeResponseBody
	GetRequestId() *string
}

type SubmitStoryboardComposeResponseBody struct {
	// The list of assets.
	//
	// example:
	//
	// [{"Status":"generating","Type":"video","Name":"47_0b24835a7a474cb1ae59a654eb583b62"}]
	Artifacts []*SubmitStoryboardComposeResponseBodyArtifacts `json:"Artifacts,omitempty" xml:"Artifacts,omitempty" type:"Repeated"`
	// The job ID.
	//
	// example:
	//
	// d89255015be749b0a449f6f72c07eef0
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A1A98A-6958-53F5-A59C-4DBA1A688952
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s SubmitStoryboardComposeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardComposeResponseBody) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardComposeResponseBody) GetArtifacts() []*SubmitStoryboardComposeResponseBodyArtifacts {
	return s.Artifacts
}

func (s *SubmitStoryboardComposeResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *SubmitStoryboardComposeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SubmitStoryboardComposeResponseBody) SetArtifacts(v []*SubmitStoryboardComposeResponseBodyArtifacts) *SubmitStoryboardComposeResponseBody {
	s.Artifacts = v
	return s
}

func (s *SubmitStoryboardComposeResponseBody) SetJobId(v string) *SubmitStoryboardComposeResponseBody {
	s.JobId = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBody) SetRequestId(v string) *SubmitStoryboardComposeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBody) Validate() error {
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

type SubmitStoryboardComposeResponseBodyArtifacts struct {
	// The ID of the asset, which is the media asset ID obtained after registration.
	//
	// example:
	//
	// xxxx77i16crgqtn96ip914bmixxxx
	AssetId *string `json:"AssetId,omitempty" xml:"AssetId,omitempty"`
	// The name of the asset. The name of the same asset must remain consistent across calls.
	//
	// example:
	//
	// test_pre
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The status of the asset. Valid values: generating, completed, and failed.
	//
	// example:
	//
	// generating
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The Asset Type. Valid values: image, audio, video, document, mainBody, and editing.
	//
	// example:
	//
	// editing
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitStoryboardComposeResponseBodyArtifacts) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardComposeResponseBodyArtifacts) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) GetAssetId() *string {
	return s.AssetId
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) GetName() *string {
	return s.Name
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) GetStatus() *string {
	return s.Status
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) GetType() *string {
	return s.Type
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) SetAssetId(v string) *SubmitStoryboardComposeResponseBodyArtifacts {
	s.AssetId = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) SetName(v string) *SubmitStoryboardComposeResponseBodyArtifacts {
	s.Name = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) SetStatus(v string) *SubmitStoryboardComposeResponseBodyArtifacts {
	s.Status = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) SetType(v string) *SubmitStoryboardComposeResponseBodyArtifacts {
	s.Type = &v
	return s
}

func (s *SubmitStoryboardComposeResponseBodyArtifacts) Validate() error {
	return dara.Validate(s)
}
