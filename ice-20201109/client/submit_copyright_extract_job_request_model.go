// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCopyrightExtractJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInput(v *SubmitCopyrightExtractJobRequestInput) *SubmitCopyrightExtractJobRequest
	GetInput() *SubmitCopyrightExtractJobRequestInput
	SetParams(v string) *SubmitCopyrightExtractJobRequest
	GetParams() *string
	SetUserData(v string) *SubmitCopyrightExtractJobRequest
	GetUserData() *string
}

type SubmitCopyrightExtractJobRequest struct {
	// The video file from which the watermark is to be extracted.
	//
	// > - The region of the OSS file or media asset must be the same as the region of the current IMS instance.
	//
	// This parameter is required.
	Input *SubmitCopyrightExtractJobRequestInput `json:"Input,omitempty" xml:"Input,omitempty" type:"Struct"`
	// The watermark job parameters in JSON string format. The following parameters are supported:
	//
	// - algoType: the algorithm type. Default value: v1. The extraction algorithm type must be the same as the algorithm type used for embedding.
	//
	//   - v1: the copyright extraction API operation for long videos.
	//
	//   - v2: the copyright extraction API operation for short videos.
	//
	// example:
	//
	// {"algoType":"v2"}
	Params *string `json:"Params,omitempty" xml:"Params,omitempty"`
	// The custom user data. The maximum length is 1,024 bytes.
	//
	// example:
	//
	// 123
	UserData *string `json:"UserData,omitempty" xml:"UserData,omitempty"`
}

func (s SubmitCopyrightExtractJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightExtractJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightExtractJobRequest) GetInput() *SubmitCopyrightExtractJobRequestInput {
	return s.Input
}

func (s *SubmitCopyrightExtractJobRequest) GetParams() *string {
	return s.Params
}

func (s *SubmitCopyrightExtractJobRequest) GetUserData() *string {
	return s.UserData
}

func (s *SubmitCopyrightExtractJobRequest) SetInput(v *SubmitCopyrightExtractJobRequestInput) *SubmitCopyrightExtractJobRequest {
	s.Input = v
	return s
}

func (s *SubmitCopyrightExtractJobRequest) SetParams(v string) *SubmitCopyrightExtractJobRequest {
	s.Params = &v
	return s
}

func (s *SubmitCopyrightExtractJobRequest) SetUserData(v string) *SubmitCopyrightExtractJobRequest {
	s.UserData = &v
	return s
}

func (s *SubmitCopyrightExtractJobRequest) Validate() error {
	if s.Input != nil {
		if err := s.Input.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitCopyrightExtractJobRequestInput struct {
	// The information about the input file. Both OSS URLs and media asset IDs are supported.
	//
	// The OSS URL must be in one of the following formats:
	//
	// 1. oss://bucket/object
	//
	// 2. http(s)://bucket.oss-[regionId].aliyuncs.com/object
	//
	// where bucket is the name of the OSS bucket that resides in the same region as the current project, and object is the file path.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss://bucket/object
	Media *string `json:"Media,omitempty" xml:"Media,omitempty"`
	// The type of the input file. Valid values:
	//
	// - OSS: the URL of an OSS file.
	//
	// - Media: the ID of a media asset.
	//
	// This parameter is required.
	//
	// example:
	//
	// OSS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitCopyrightExtractJobRequestInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitCopyrightExtractJobRequestInput) GoString() string {
	return s.String()
}

func (s *SubmitCopyrightExtractJobRequestInput) GetMedia() *string {
	return s.Media
}

func (s *SubmitCopyrightExtractJobRequestInput) GetType() *string {
	return s.Type
}

func (s *SubmitCopyrightExtractJobRequestInput) SetMedia(v string) *SubmitCopyrightExtractJobRequestInput {
	s.Media = &v
	return s
}

func (s *SubmitCopyrightExtractJobRequestInput) SetType(v string) *SubmitCopyrightExtractJobRequestInput {
	s.Type = &v
	return s
}

func (s *SubmitCopyrightExtractJobRequestInput) Validate() error {
	return dara.Validate(s)
}
