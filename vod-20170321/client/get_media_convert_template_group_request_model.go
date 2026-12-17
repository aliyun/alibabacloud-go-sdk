// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMediaConvertTemplateGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTranscodeTemplateGroupId(v string) *GetMediaConvertTemplateGroupRequest
	GetTranscodeTemplateGroupId() *string
}

type GetMediaConvertTemplateGroupRequest struct {
	// The ID of the transcoding template group. You can only query MC transcoding template groups created by calling AddMediaConvertTemplateGroup.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4c71a339fe52b4fa6f4527****
	TranscodeTemplateGroupId *string `json:"TranscodeTemplateGroupId,omitempty" xml:"TranscodeTemplateGroupId,omitempty"`
}

func (s GetMediaConvertTemplateGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMediaConvertTemplateGroupRequest) GoString() string {
	return s.String()
}

func (s *GetMediaConvertTemplateGroupRequest) GetTranscodeTemplateGroupId() *string {
	return s.TranscodeTemplateGroupId
}

func (s *GetMediaConvertTemplateGroupRequest) SetTranscodeTemplateGroupId(v string) *GetMediaConvertTemplateGroupRequest {
	s.TranscodeTemplateGroupId = &v
	return s
}

func (s *GetMediaConvertTemplateGroupRequest) Validate() error {
	return dara.Validate(s)
}
