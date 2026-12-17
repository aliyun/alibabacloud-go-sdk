// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMediaConvertTemplateGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetForceDelGroup(v string) *DeleteMediaConvertTemplateGroupRequest
	GetForceDelGroup() *string
	SetTranscodeTemplateGroupId(v string) *DeleteMediaConvertTemplateGroupRequest
	GetTranscodeTemplateGroupId() *string
	SetTranscodeTemplateIdList(v string) *DeleteMediaConvertTemplateGroupRequest
	GetTranscodeTemplateIdList() *string
}

type DeleteMediaConvertTemplateGroupRequest struct {
	// Specifies whether to delete the entire transcoding template group. Valid values: **true**: deletes the entire transcoding template group. This is the default value. **false**: deletes only the transcoding templates specified in **TranscodeTemplateIdList**.
	//
	// example:
	//
	// false
	ForceDelGroup *string `json:"ForceDelGroup,omitempty" xml:"ForceDelGroup,omitempty"`
	// The ID of the transcoding template group. Only letters, digits, underscores (_), and hyphens (-) are supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// 4c71a339fe52b4fa6f4527****
	TranscodeTemplateGroupId *string `json:"TranscodeTemplateGroupId,omitempty" xml:"TranscodeTemplateGroupId,omitempty"`
	// The list of IDs of the transcoding templates to be deleted. Separate multiple IDs with commas (,). A maximum of 20 IDs are supported. This parameter is required when **ForceDelGroup*	- is set to **false**.
	//
	// example:
	//
	// e0d1a64b2e5f3c8a9b0c1d2e3f4051****,4c71a339fe52b4fa6f4527****
	TranscodeTemplateIdList *string `json:"TranscodeTemplateIdList,omitempty" xml:"TranscodeTemplateIdList,omitempty"`
}

func (s DeleteMediaConvertTemplateGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMediaConvertTemplateGroupRequest) GoString() string {
	return s.String()
}

func (s *DeleteMediaConvertTemplateGroupRequest) GetForceDelGroup() *string {
	return s.ForceDelGroup
}

func (s *DeleteMediaConvertTemplateGroupRequest) GetTranscodeTemplateGroupId() *string {
	return s.TranscodeTemplateGroupId
}

func (s *DeleteMediaConvertTemplateGroupRequest) GetTranscodeTemplateIdList() *string {
	return s.TranscodeTemplateIdList
}

func (s *DeleteMediaConvertTemplateGroupRequest) SetForceDelGroup(v string) *DeleteMediaConvertTemplateGroupRequest {
	s.ForceDelGroup = &v
	return s
}

func (s *DeleteMediaConvertTemplateGroupRequest) SetTranscodeTemplateGroupId(v string) *DeleteMediaConvertTemplateGroupRequest {
	s.TranscodeTemplateGroupId = &v
	return s
}

func (s *DeleteMediaConvertTemplateGroupRequest) SetTranscodeTemplateIdList(v string) *DeleteMediaConvertTemplateGroupRequest {
	s.TranscodeTemplateIdList = &v
	return s
}

func (s *DeleteMediaConvertTemplateGroupRequest) Validate() error {
	return dara.Validate(s)
}
