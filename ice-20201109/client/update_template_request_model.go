// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfig(v string) *UpdateTemplateRequest
	GetConfig() *string
	SetCoverUrl(v string) *UpdateTemplateRequest
	GetCoverUrl() *string
	SetName(v string) *UpdateTemplateRequest
	GetName() *string
	SetPreviewMedia(v string) *UpdateTemplateRequest
	GetPreviewMedia() *string
	SetRelatedMediaids(v string) *UpdateTemplateRequest
	GetRelatedMediaids() *string
	SetSource(v string) *UpdateTemplateRequest
	GetSource() *string
	SetStatus(v string) *UpdateTemplateRequest
	GetStatus() *string
	SetTemplateId(v string) *UpdateTemplateRequest
	GetTemplateId() *string
}

type UpdateTemplateRequest struct {
	// The template configuration. For more information, see [Common template configuration details](https://help.aliyun.com/document_detail/456193.html).
	//
	// example:
	//
	// {
	//
	//     "VideoTracks": [
	//
	//         {
	//
	//             "VideoTrackClips": [
	//
	//                 {
	//
	//                     "Sys_Type" : "ArrayItems",
	//
	//                     "Sys_ArrayObject" : "$VideoArray",
	//
	//                     "Sys_Template" : {
	//
	//                         "MediaId" : "$MediaId"
	//
	//                     }
	//
	//                 }
	//
	//             ]
	//
	//         }
	//
	//     ]
	//
	// }
	Config *string `json:"Config,omitempty" xml:"Config,omitempty"`
	// The URL of the template cover.
	//
	// example:
	//
	// http://example-bucket.oss-cn-shanghai.aliyuncs.com/cover.jpg
	CoverUrl *string `json:"CoverUrl,omitempty" xml:"CoverUrl,omitempty"`
	// The name of the cloud editing template.
	//
	// example:
	//
	// Cloud Clip Template 1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The ID of the preview video media asset.
	//
	// example:
	//
	// 1ae320b48fb04483915d4f2cd8ac****
	PreviewMedia *string `json:"PreviewMedia,omitempty" xml:"PreviewMedia,omitempty"`
	// The media assets associated with the template, used by the common template editor.
	//
	// example:
	//
	// {"video":["f64c6acc840247edb6b12f575c66****","9675dcf040ba4525bb037c29d156****"],"audio":["62a54019d9114009a5ae9bcfd70b****"],"image":["743ffbeb7e004c758cdc1fb34c04****"]}
	RelatedMediaids *string `json:"RelatedMediaids,omitempty" xml:"RelatedMediaids,omitempty"`
	// The update source. Default value: OpenAPI. Valid values:
	//
	// - AliyunConsole: Created through the Alibaba Cloud Management Console.
	//
	// - OpenAPI: Created through OpenAPI.
	//
	// - WebSDK: Created through WebSDK.
	//
	// example:
	//
	// OpenAPI
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The template status. Valid values:
	//
	// - Available: Normal.
	//
	// - Created: Created but unavailable.
	//
	// - Uploading: Uploading.
	//
	// - Processing: Analyzing the advanced template.
	//
	// - UploadFailed: Upload failed.
	//
	// - ProcessFailed: Advanced template analysis failed.
	//
	// > After an advanced template is created, it requires analysis time and its status is Processing. The template is unavailable during this period and can only be used when its status changes to Available. The analysis time depends on the template file size and typically ranges from 10 seconds to 5 minutes.
	//
	// example:
	//
	// Available
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the cloud editing template. You can obtain the ID from the [Intelligent Media Services console](https://ice.console.aliyun.com/production/template/list/common) or the response parameters of the [CreateTemplate](https://help.aliyun.com/document_detail/441161.html) operation.
	//
	// example:
	//
	// 23923ec3318f4c359e42e1e5b296****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s UpdateTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateTemplateRequest) GetConfig() *string {
	return s.Config
}

func (s *UpdateTemplateRequest) GetCoverUrl() *string {
	return s.CoverUrl
}

func (s *UpdateTemplateRequest) GetName() *string {
	return s.Name
}

func (s *UpdateTemplateRequest) GetPreviewMedia() *string {
	return s.PreviewMedia
}

func (s *UpdateTemplateRequest) GetRelatedMediaids() *string {
	return s.RelatedMediaids
}

func (s *UpdateTemplateRequest) GetSource() *string {
	return s.Source
}

func (s *UpdateTemplateRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateTemplateRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *UpdateTemplateRequest) SetConfig(v string) *UpdateTemplateRequest {
	s.Config = &v
	return s
}

func (s *UpdateTemplateRequest) SetCoverUrl(v string) *UpdateTemplateRequest {
	s.CoverUrl = &v
	return s
}

func (s *UpdateTemplateRequest) SetName(v string) *UpdateTemplateRequest {
	s.Name = &v
	return s
}

func (s *UpdateTemplateRequest) SetPreviewMedia(v string) *UpdateTemplateRequest {
	s.PreviewMedia = &v
	return s
}

func (s *UpdateTemplateRequest) SetRelatedMediaids(v string) *UpdateTemplateRequest {
	s.RelatedMediaids = &v
	return s
}

func (s *UpdateTemplateRequest) SetSource(v string) *UpdateTemplateRequest {
	s.Source = &v
	return s
}

func (s *UpdateTemplateRequest) SetStatus(v string) *UpdateTemplateRequest {
	s.Status = &v
	return s
}

func (s *UpdateTemplateRequest) SetTemplateId(v string) *UpdateTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateTemplateRequest) Validate() error {
	return dara.Validate(s)
}
