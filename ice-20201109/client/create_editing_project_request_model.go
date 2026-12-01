// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateEditingProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessConfig(v string) *CreateEditingProjectRequest
	GetBusinessConfig() *string
	SetClipsParam(v string) *CreateEditingProjectRequest
	GetClipsParam() *string
	SetCoverURL(v string) *CreateEditingProjectRequest
	GetCoverURL() *string
	SetDescription(v string) *CreateEditingProjectRequest
	GetDescription() *string
	SetMaterialMaps(v string) *CreateEditingProjectRequest
	GetMaterialMaps() *string
	SetProjectType(v string) *CreateEditingProjectRequest
	GetProjectType() *string
	SetTemplateId(v string) *CreateEditingProjectRequest
	GetTemplateId() *string
	SetTemplateType(v string) *CreateEditingProjectRequest
	GetTemplateType() *string
	SetTimeline(v string) *CreateEditingProjectRequest
	GetTimeline() *string
	SetTitle(v string) *CreateEditingProjectRequest
	GetTitle() *string
}

type CreateEditingProjectRequest struct {
	// The business configuration of the project. You can ignore this parameter for standard editing projects.
	//
	// - If the project is a live streaming editing project, OutputMediaConfig.StorageLocation is required.
	//
	// - If OutputMediaConfig.Path is not specified, the produced live streaming clips are stored in the root directory by default.
	//
	// - OutputMediaTarget can be set to vod-media or oss-object. If not specified, the default value is oss-object.
	//
	// - If OutputMediaTarget is set to vod-media, the Path parameter does not take effect.
	//
	// example:
	//
	// { "OutputMediaConfig" : { "StorageLocation": "test-bucket.oss-cn-shanghai.aliyuncs.com", "Path": "test-path" }, "OutputMediaTarget": "oss-object", "ReservationTime": "2021-06-21T08:05:00Z" }
	BusinessConfig *string `json:"BusinessConfig,omitempty" xml:"BusinessConfig,omitempty"`
	// The material parameters for the template in JSON format. If TemplateId is specified, ClipsParam must also be specified. For more information about the format, see [Create and use standard templates](https://help.aliyun.com/document_detail/445399.html) and [Create and use advanced templates](https://help.aliyun.com/document_detail/445389.html).
	//
	// example:
	//
	// See the template documentation
	ClipsParam *string `json:"ClipsParam,omitempty" xml:"ClipsParam,omitempty"`
	// The cover of the cloud editing project.
	//
	// example:
	//
	// https://example.com/example.png
	CoverURL *string `json:"CoverURL,omitempty" xml:"CoverURL,omitempty"`
	// The description of the cloud editing project.
	//
	// example:
	//
	// Description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The materials associated with the project. Separate multiple material IDs with commas (,). You can associate up to 10 material IDs of each type.
	//
	// example:
	//
	// {"video":"*****2e057304fcd9b145c5cafc*****", "image":"****8021a8d493da643c8acd98*****,*****cb6307a4edea614d8b3f3c*****", "liveStream": "[{\"appName\":\"testrecord\",\"domainName\":\"test.alivecdn.com\",\"liveUrl\":\"rtmp://test.alivecdn.com/testrecord/teststream\",\"streamName\":\"teststream\"}]", "editingProject": "*****9b145c5cafc2e057304fcd*****"}
	MaterialMaps *string `json:"MaterialMaps,omitempty" xml:"MaterialMaps,omitempty"`
	// The type of the editing project.
	//
	// - EditingProject: standard editing project.
	//
	// - LiveEditingProject: live streaming editing project.
	//
	// example:
	//
	// LiveEditingProject
	ProjectType *string `json:"ProjectType,omitempty" xml:"ProjectType,omitempty"`
	// The template ID. You can use a template to quickly build a timeline.
	//
	// 	Notice: You must specify either Timeline or TemplateId, but not both. If TemplateId is specified, ClipsParam must also be specified.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The templatetype. This parameter is required when you create a cloud editing project based on a template. Default value: Timeline.
	//
	// Valid values:
	//
	// - Timeline: standard template.
	//
	// - VETemplate: advanced template.
	//
	// example:
	//
	// Timeline
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The timeline of the cloud editing project in JSON format.
	//
	// example:
	//
	// {"VideoTracks":[{"VideoTrackClips":[{"MediaId":"****4d7cf14dc7b83b0e801c****"},{"MediaId":"****4d7cf14dc7b83b0e801c****"}]}]}
	Timeline *string `json:"Timeline,omitempty" xml:"Timeline,omitempty"`
	// The title of the cloud editing project.
	//
	// This parameter is required.
	//
	// example:
	//
	// example
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s CreateEditingProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateEditingProjectRequest) GoString() string {
	return s.String()
}

func (s *CreateEditingProjectRequest) GetBusinessConfig() *string {
	return s.BusinessConfig
}

func (s *CreateEditingProjectRequest) GetClipsParam() *string {
	return s.ClipsParam
}

func (s *CreateEditingProjectRequest) GetCoverURL() *string {
	return s.CoverURL
}

func (s *CreateEditingProjectRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateEditingProjectRequest) GetMaterialMaps() *string {
	return s.MaterialMaps
}

func (s *CreateEditingProjectRequest) GetProjectType() *string {
	return s.ProjectType
}

func (s *CreateEditingProjectRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *CreateEditingProjectRequest) GetTemplateType() *string {
	return s.TemplateType
}

func (s *CreateEditingProjectRequest) GetTimeline() *string {
	return s.Timeline
}

func (s *CreateEditingProjectRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateEditingProjectRequest) SetBusinessConfig(v string) *CreateEditingProjectRequest {
	s.BusinessConfig = &v
	return s
}

func (s *CreateEditingProjectRequest) SetClipsParam(v string) *CreateEditingProjectRequest {
	s.ClipsParam = &v
	return s
}

func (s *CreateEditingProjectRequest) SetCoverURL(v string) *CreateEditingProjectRequest {
	s.CoverURL = &v
	return s
}

func (s *CreateEditingProjectRequest) SetDescription(v string) *CreateEditingProjectRequest {
	s.Description = &v
	return s
}

func (s *CreateEditingProjectRequest) SetMaterialMaps(v string) *CreateEditingProjectRequest {
	s.MaterialMaps = &v
	return s
}

func (s *CreateEditingProjectRequest) SetProjectType(v string) *CreateEditingProjectRequest {
	s.ProjectType = &v
	return s
}

func (s *CreateEditingProjectRequest) SetTemplateId(v string) *CreateEditingProjectRequest {
	s.TemplateId = &v
	return s
}

func (s *CreateEditingProjectRequest) SetTemplateType(v string) *CreateEditingProjectRequest {
	s.TemplateType = &v
	return s
}

func (s *CreateEditingProjectRequest) SetTimeline(v string) *CreateEditingProjectRequest {
	s.Timeline = &v
	return s
}

func (s *CreateEditingProjectRequest) SetTitle(v string) *CreateEditingProjectRequest {
	s.Title = &v
	return s
}

func (s *CreateEditingProjectRequest) Validate() error {
	return dara.Validate(s)
}
